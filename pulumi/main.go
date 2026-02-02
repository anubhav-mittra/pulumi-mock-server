package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pulumi/pulumi-gcp/sdk/v7/go/gcp/cloudfunctionsv2"
	"github.com/pulumi/pulumi-gcp/sdk/v7/go/gcp/organizations"
	"github.com/pulumi/pulumi-gcp/sdk/v7/go/gcp/projects"
	"github.com/pulumi/pulumi-gcp/sdk/v7/go/gcp/serviceaccount"
	"github.com/pulumi/pulumi-gcp/sdk/v7/go/gcp/storage"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi/config"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		// Get configuration
		// Try gcp:project first (standard Pulumi GCP config), fallback to custom config
		conf := config.New(ctx, "")
		projectID := conf.Get("gcp:project")
		if projectID == "" {
			projectID = conf.Require("project")
		}
		project := pulumi.String(projectID)

		functionName := conf.Get("functionName")
		if functionName == "" {
			functionName = "mock-server"
		}
		region := conf.Get("region")
		if region == "" {
			region = "us-central1"
		}

		// Enable required APIs
		requiredAPIs := []string{
			"cloudfunctions.googleapis.com",
			"cloudbuild.googleapis.com",
			"run.googleapis.com",
			"firestore.googleapis.com",
		}

		var apiServices []*projects.Service
		for _, api := range requiredAPIs {
			apiService, err := projects.NewService(ctx, fmt.Sprintf("api-%s", api), &projects.ServiceArgs{
				Project:                  project,
				Service:                  pulumi.String(api),
				DisableDependentServices: pulumi.Bool(false),
			})
			if err != nil {
				return err
			}
			apiServices = append(apiServices, apiService)
		}

		// Create service account for the function
		serviceAccount, err := serviceaccount.NewAccount(ctx, "function-sa", &serviceaccount.AccountArgs{
			AccountId:   pulumi.String(fmt.Sprintf("%s-sa", functionName)),
			DisplayName: pulumi.String("Mock Server Function Service Account"),
			Project:     project,
		})
		if err != nil {
			return err
		}

		// Grant Firestore access to the service account
		// Get the project number (needed for GCS bucket naming)
		projectIDStr := projectID
		projectNumber, err := organizations.LookupProject(ctx, &organizations.LookupProjectArgs{
			ProjectId: &projectIDStr,
		}, nil)
		if err != nil {
			return err
		}

		// Grant Firestore User role
		_, err = projects.NewIAMMember(ctx, "firestore-access", &projects.IAMMemberArgs{
			Project: project,
			Role:    pulumi.String("roles/datastore.user"),
			Member:  pulumi.Sprintf("serviceAccount:%s", serviceAccount.Email),
		})
		if err != nil {
			return err
		}

		// Cloud Functions Gen 2 uses a default bucket: {project-number}-gcf-sources
		// This bucket is typically auto-created, but we'll reference it
		sourceBucketName := fmt.Sprintf("%s-gcf-sources", projectNumber.Number)

		// Get the absolute paths
		// Pulumi runs from the pulumi directory, so we need to go up one level
		workDir, err := os.Getwd()
		if err != nil {
			return err
		}
		repoRoot := filepath.Join(workDir, "..")
		functionDir := filepath.Join(repoRoot, "function")
		configDir := filepath.Join(repoRoot, "config")

		// Create an archive with the correct structure for Cloud Functions:
		// The function code (main.go, handler.go, etc.) should be at the root
		// The config directory should be accessible as ./config/
		// We'll create a structured archive
		sourceArchive := pulumi.NewAssetArchive(map[string]interface{}{
			// Function files at root
			"main.go":    pulumi.NewFileAsset(filepath.Join(functionDir, "main.go")),
			"handler.go": pulumi.NewFileAsset(filepath.Join(functionDir, "handler.go")),
			"config.go":  pulumi.NewFileAsset(filepath.Join(functionDir, "config.go")),
			"go.mod":     pulumi.NewFileAsset(filepath.Join(functionDir, "go.mod")),
			// Config directory
			"config": pulumi.NewFileArchive(configDir),
		})

		// Create a temporary bucket for the source archive
		// Note: In production, you might want to use the default gcf-sources bucket
		// but we need to ensure it exists first
		sourceBucket, err := storage.NewBucket(ctx, "gcf-sources", &storage.BucketArgs{
			Name:     pulumi.String(sourceBucketName),
			Location: pulumi.String(region),
			Project:  project,
		}, pulumi.Protect(false))
		if err != nil {
			return err
		}

		// Upload the source archive to Cloud Storage
		sourceObjectName := "mock-server-source.zip"
		sourceObject, err := storage.NewBucketObject(ctx, "function-source", &storage.BucketObjectArgs{
			Bucket: sourceBucket.Name,
			Name:   pulumi.String(sourceObjectName),
			Source: sourceArchive,
		})
		if err != nil {
			return err
		}

		// Create Cloud Function Gen 2
		function, err := cloudfunctionsv2.NewFunction(ctx, "mock-function", &cloudfunctionsv2.FunctionArgs{
			Name:        pulumi.String(functionName),
			Location:    pulumi.String(region),
			Description: pulumi.String("Configurable mock HTTP API server"),
			BuildConfig: &cloudfunctionsv2.FunctionBuildConfigArgs{
				Runtime:    pulumi.String("go121"),
				EntryPoint: pulumi.String("MockHandler"),
				Source: &cloudfunctionsv2.FunctionBuildConfigSourceArgs{
					StorageSource: &cloudfunctionsv2.FunctionBuildConfigSourceStorageSourceArgs{
						Bucket: sourceBucket.Name,
						Object: sourceObject.Name,
					},
				},
			},
			ServiceConfig: &cloudfunctionsv2.FunctionServiceConfigArgs{
				MaxInstanceCount:    pulumi.Int(3),
				MinInstanceCount:    pulumi.Int(1),
				AvailableMemory:     pulumi.String("256Mi"),
				TimeoutSeconds:      pulumi.Int(60),
				ServiceAccountEmail: serviceAccount.Email,
				EnvironmentVariables: pulumi.StringMap{
					"MOCK_CONFIG_PATH": pulumi.String("config/mock-config.yaml"),
				},
				IngressSettings:            pulumi.String("ALLOW_ALL"),
				AllTrafficOnLatestRevision: pulumi.Bool(true),
			},
		}, pulumi.DependsOn([]pulumi.Resource{
			sourceBucket,
			sourceObject,
			apiServices[0],
			apiServices[1],
			apiServices[2],
			apiServices[3],
		}))
		if err != nil {
			return err
		}

		// Export the function URL
		ctx.Export("functionUrl", function.ServiceConfig.ApplyT(func(config *cloudfunctionsv2.FunctionServiceConfig) (string, error) {
			if config.Uri != nil {
				return *config.Uri, nil
			}
			return "", fmt.Errorf("function URL not available")
		}).(pulumi.StringOutput))

		ctx.Export("functionName", function.Name)
		ctx.Export("serviceAccountEmail", serviceAccount.Email)
		ctx.Export("project", project)

		return nil
	})
}
