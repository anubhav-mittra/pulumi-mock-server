package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

// RouteConfig defines a single route configuration
type RouteConfig struct {
	Method  string            `yaml:"method"`
	Path    string            `yaml:"path"`
	Status  int               `yaml:"status"`
	Headers map[string]string `yaml:"headers,omitempty"`
	Body    interface{}       `yaml:"body,omitempty"`
	// BodyFile points to a JSON file (relative to config directory) whose contents
	// will be parsed and stored into the route's Body during config load.
	BodyFile  string           `yaml:"bodyFile,omitempty"`
	Delay     string           `yaml:"delay,omitempty"` // e.g., "100ms", "1s"
	Firestore *FirestoreConfig `yaml:"firestore,omitempty"`
}

// FirestoreConfig defines Firestore operations
type FirestoreConfig struct {
	Read  *ReadConfig  `yaml:"read,omitempty"`
	Write *WriteConfig `yaml:"write,omitempty"`
}

// ReadConfig defines a Firestore read operation
type ReadConfig struct {
	Collection string `yaml:"collection"`
	Document   string `yaml:"document"`
	Field      string `yaml:"field,omitempty"` // Optional: read specific field
}

// WriteConfig defines a Firestore write operation
type WriteConfig struct {
	Collection string                 `yaml:"collection"`
	Document   string                 `yaml:"document"`
	Data       map[string]interface{} `yaml:"data,omitempty"`
	// RequestFields lists selectors of request data to store in Firestore.
	// Supported selectors: "body", "header:<Name>", "query:<name>", "method", "path", "remote_addr"
	RequestFields []string `yaml:"requestFields,omitempty"`
}

// MockConfig is the root configuration structure
type MockConfig struct {
	Routes []RouteConfig `yaml:"routes"`
}

var config *MockConfig

// LoadConfig loads the mock configuration from YAML file
func LoadConfig(configPath string) error {
	// Default to config/mock-config.yaml if not specified
	if configPath == "" {
		configPath = "config/mock-config.yaml"
	}

	// Try to find config file relative to function directory
	// Cloud Functions run from the function directory
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		// Try parent directory
		configPath = filepath.Join("..", configPath)
	}

	file, err := os.Open(configPath)
	if err != nil {
		return fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg MockConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	// Resolve and parse any BodyFile entries relative to the config file directory.
	configDir := filepath.Dir(configPath)
	for i := range cfg.Routes {
		r := &cfg.Routes[i]
		if r.BodyFile != "" {
			bodyPath := r.BodyFile
			if !filepath.IsAbs(bodyPath) {
				bodyPath = filepath.Join(configDir, bodyPath)
			}
			b, err := os.ReadFile(bodyPath)
			if err != nil {
				return fmt.Errorf("failed to read body file for route %s %s: %w", r.Method, r.Path, err)
			}
			// Try to parse JSON body
			var parsed interface{}
			if err := yaml.Unmarshal(b, &parsed); err == nil {
				// YAML unmarshal lets JSON and YAML both be accepted — prefer structured result
				r.Body = parsed
			} else if err := json.Unmarshal(b, &parsed); err == nil {
				r.Body = parsed
			} else {
				return fmt.Errorf("failed to parse body file %s for route %s %s: %w", bodyPath, r.Method, r.Path, err)
			}
		}
	}

	config = &cfg
	return nil
}

// GetConfig returns the loaded configuration
func GetConfig() *MockConfig {
	return config
}

// FindRoute finds a matching route for the given method and path
func FindRoute(method, path string) *RouteConfig {
	if config == nil {
		return nil
	}

	for i := range config.Routes {
		route := &config.Routes[i]
		if route.Method == method && route.Path == path {
			return route
		}
	}

	return nil
}

// ParseDelay parses a delay string (e.g., "100ms", "1s") into a duration
func ParseDelay(delayStr string) (time.Duration, error) {
	if delayStr == "" {
		return 0, nil
	}
	return time.ParseDuration(delayStr)
}
