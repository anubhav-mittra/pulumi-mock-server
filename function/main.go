package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/GoogleCloudPlatform/functions-framework-go/functions"
)

func init() {
	// Load configuration at startup
	configPath := os.Getenv("MOCK_CONFIG_PATH")
	if configPath == "" {
		configPath = "config/mock-config.yaml"
	}

	if err := LoadConfig(configPath); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize Firestore if project ID is set
	projectID := os.Getenv("GCP_PROJECT")
	if projectID == "" {
		projectID = os.Getenv("GOOGLE_CLOUD_PROJECT")
	}

	if projectID != "" {
		ctx := context.Background()
		if err := InitFirestore(ctx, projectID); err != nil {
			log.Printf("Warning: Failed to initialize Firestore (will continue without it): %v", err)
		} else {
			log.Printf("Firestore initialized for project: %s", projectID)
		}
	}

	// Register HTTP function
	functions.HTTP("MockHandler", MockHandler)
}

func main() {
	// This is only used for local testing
	// In Cloud Functions, the init() function is called automatically
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting mock server on port %s", port)
	log.Printf("Loaded %d routes", len(GetConfig().Routes))

	http.HandleFunc("/", MockHandler)
	if err := http.ListenAndServe(fmt.Sprintf(":%s", port), nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
