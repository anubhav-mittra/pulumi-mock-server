package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"cloud.google.com/go/firestore"
)

// FirestoreClient is a small interface used by the function to interact with Firestore.
// It is intentionally minimal to make testing easy.
type FirestoreClient interface {
	Get(ctx context.Context, collection, document string) (map[string]interface{}, error)
	Set(ctx context.Context, collection, document string, data map[string]interface{}) error
	Close() error
}

// fsClient is the active Firestore client used by handlers. Tests can set a mock
// client using SetFirestoreClient.
var fsClient FirestoreClient

// SetFirestoreClient sets the active Firestore client (useful for tests).
func SetFirestoreClient(c FirestoreClient) {
	fsClient = c
}

// prodFirestore is a thin wrapper around the real firestore.Client implementing FirestoreClient.
type prodFirestore struct {
	client *firestore.Client
}

func (p *prodFirestore) Get(ctx context.Context, collection, document string) (map[string]interface{}, error) {
	doc, err := p.client.Collection(collection).Doc(document).Get(ctx)
	if err != nil {
		return nil, err
	}
	return doc.Data(), nil
}

func (p *prodFirestore) Set(ctx context.Context, collection, document string, data map[string]interface{}) error {
	_, err := p.client.Collection(collection).Doc(document).Set(ctx, data)
	return err
}

func (p *prodFirestore) Close() error {
	return p.client.Close()
}

// InitFirestore initializes the Firestore client
func InitFirestore(ctx context.Context, projectID string) error {
	client, err := firestore.NewClient(ctx, projectID)
	if err != nil {
		return fmt.Errorf("failed to create firestore client: %w", err)
	}
	SetFirestoreClient(&prodFirestore{client: client})
	return nil
}

// CloseFirestore closes the Firestore client
func CloseFirestore() error {
	if fsClient != nil {
		return fsClient.Close()
	}
	return nil
}

// handleFirestoreRead performs a Firestore read operation
func handleFirestoreRead(ctx context.Context, cfg *ReadConfig) (interface{}, error) {
	if fsClient == nil {
		return nil, fmt.Errorf("firestore client not initialized")
	}

	data, err := fsClient.Get(ctx, cfg.Collection, cfg.Document)
	if err != nil {
		return nil, fmt.Errorf("failed to read document: %w", err)
	}

	// If a specific field is requested, return only that field
	if cfg.Field != "" {
		if value, ok := data[cfg.Field]; ok {
			return value, nil
		}
		return nil, fmt.Errorf("field %s not found", cfg.Field)
	}

	return data, nil
}

// handleFirestoreWrite performs a Firestore write operation
// Now accepts the request to allow writing request-derived fields.
func handleFirestoreWrite(ctx context.Context, cfg *WriteConfig, r *http.Request) error {
	if fsClient == nil {
		return fmt.Errorf("firestore client not initialized")
	}

	// Start with static data if any
	writeData := map[string]interface{}{}
	if cfg.Data != nil {
		for k, v := range cfg.Data {
			writeData[k] = v
		}
	}

	// If request fields are requested, extract and merge them
	for _, field := range cfg.RequestFields {
		val, err := extractRequestField(r, field)
		if err != nil {
			return fmt.Errorf("failed to extract request field '%s': %w", field, err)
		}
		// Use the field name as the key when adding to Firestore document.
		// For selectors with ':' we use the part after ':' as key when applicable.
		key := field
		if idx := strings.Index(field, ":"); idx >= 0 {
			key = field[idx+1:]
		}
		writeData[key] = val
	}

	if err := fsClient.Set(ctx, cfg.Collection, cfg.Document, writeData); err != nil {
		return fmt.Errorf("failed to write document: %w", err)
	}

	return nil
}

// extractRequestField extracts supported pieces of the request based on selector strings.
// Supported selectors:
//   - "body" -> parses JSON body or returns raw string
//   - "header:<Name>" -> header value
//   - "query:<name>" -> query param value
//   - "method", "path", "remote_addr"
func extractRequestField(r *http.Request, selector string) (interface{}, error) {
	selector = strings.TrimSpace(selector)
	selectorLower := strings.ToLower(selector)

	switch {
	case selectorLower == "body":
		// Read the body safely and restore it so others can read if needed.
		if r.Body == nil {
			return nil, nil
		}
		b, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, fmt.Errorf("reading body: %w", err)
		}
		// Restore body for potential future reads
		r.Body = io.NopCloser(bytes.NewReader(b))

		// Try JSON decode
		var js interface{}
		if len(b) == 0 {
			return nil, nil
		}
		if err := json.Unmarshal(b, &js); err == nil {
			return js, nil
		}
		// Not JSON; return raw string
		return string(b), nil

	case strings.HasPrefix(selectorLower, "header:") || strings.HasPrefix(selectorLower, "headers:"):
		parts := strings.SplitN(selector, ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid header selector")
		}
		name := strings.TrimSpace(parts[1])
		return r.Header.Get(name), nil

	case strings.HasPrefix(selectorLower, "query:"):
		parts := strings.SplitN(selector, ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid query selector")
		}
		name := strings.TrimSpace(parts[1])
		return r.URL.Query().Get(name), nil

	case selectorLower == "method":
		return r.Method, nil

	case selectorLower == "path":
		return r.URL.Path, nil

	case selectorLower == "remote_addr":
		return r.RemoteAddr, nil

	default:
		return nil, fmt.Errorf("unsupported request field selector: %s", selector)
	}
}

// MockHandler handles HTTP requests and routes them based on configuration
func MockHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Find matching route
	route := FindRoute(r.Method, r.URL.Path)
	if route == nil {
		http.NotFound(w, r)
		return
	}

	// Apply artificial delay if configured
	if route.Delay != "" {
		delay, err := ParseDelay(route.Delay)
		if err != nil {
			log.Printf("Warning: invalid delay format '%s': %v", route.Delay, err)
		} else if delay > 0 {
			time.Sleep(delay)
		}
	}

	// Handle Firestore operations
	var firestoreData interface{}
	if route.Firestore != nil {
		if route.Firestore.Read != nil {
			data, err := handleFirestoreRead(ctx, route.Firestore.Read)
			if err != nil {
				log.Printf("Firestore read error: %v", err)
				http.Error(w, fmt.Sprintf("Firestore read error: %v", err), http.StatusInternalServerError)
				return
			}
			firestoreData = data
		}

		if route.Firestore.Write != nil {
			if err := handleFirestoreWrite(ctx, route.Firestore.Write, r); err != nil {
				log.Printf("Firestore write error: %v", err)
				http.Error(w, fmt.Sprintf("Firestore write error: %v", err), http.StatusInternalServerError)
				return
			}
		}
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/json")
	for key, value := range route.Headers {
		w.Header().Set(key, value)
	}

	// Determine response body
	var responseBody interface{}
	if firestoreData != nil && route.Body == nil {
		// Use Firestore data as response if no body is configured
		responseBody = firestoreData
	} else if route.Body != nil {
		responseBody = route.Body
	} else {
		responseBody = map[string]string{"message": "OK"}
	}

	// Set status code and write response
	w.WriteHeader(route.Status)
	if err := json.NewEncoder(w).Encode(responseBody); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}
