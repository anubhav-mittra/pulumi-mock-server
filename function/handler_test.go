package main

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// mockFS is a simple in-memory Firestore mock for testing write behavior.
type mockFS struct {
	lastCollection string
	lastDocument   string
	lastData       map[string]interface{}
}

func (m *mockFS) Get(ctx context.Context, collection, document string) (map[string]interface{}, error) {
	return map[string]interface{}{"_mock": true}, nil
}

func (m *mockFS) Set(ctx context.Context, collection, document string, data map[string]interface{}) error {
	m.lastCollection = collection
	m.lastDocument = document
	m.lastData = data
	return nil
}

func (m *mockFS) Close() error { return nil }

func TestExtractRequestField_BodyJSON(t *testing.T) {
	r := &http.Request{Body: io.NopCloser(strings.NewReader(`{"foo":"bar"}`)), Method: "POST", URL: &url.URL{Path: "/"}}
	v, err := extractRequestField(r, "body")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	m, ok := v.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map, got %#v", v)
	}
	if m["foo"] != "bar" {
		t.Fatalf("unexpected value: %#v", m)
	}
}

func TestExtractRequestField_BodyRaw(t *testing.T) {
	r := &http.Request{Body: io.NopCloser(strings.NewReader("plain text")), Method: "POST", URL: &url.URL{Path: "/"}}
	v, err := extractRequestField(r, "body")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s, ok := v.(string); !ok || s != "plain text" {
		t.Fatalf("unexpected value: %#v", v)
	}
}

func TestExtractRequestField_HeaderQueryMethodPathRemote(t *testing.T) {
	r := &http.Request{Method: "PUT", URL: &url.URL{Path: "/test", RawQuery: "q=1"}, Header: http.Header{}, RemoteAddr: "1.2.3.4:1234"}
	r.Header.Set("X-Test", "abc")

	v, err := extractRequestField(r, "header:X-Test")
	if err != nil {
		t.Fatalf("header error: %v", err)
	}
	if v != "abc" {
		t.Fatalf("unexpected header value: %#v", v)
	}

	v, err = extractRequestField(r, "query:q")
	if err != nil {
		t.Fatalf("query error: %v", err)
	}
	if v != "1" {
		t.Fatalf("unexpected query value: %#v", v)
	}

	v, err = extractRequestField(r, "method")
	if err != nil {
		t.Fatalf("method error: %v", err)
	}
	if v != "PUT" {
		t.Fatalf("unexpected method value: %#v", v)
	}

	v, err = extractRequestField(r, "path")
	if err != nil {
		t.Fatalf("path error: %v", err)
	}
	if v != "/test" {
		t.Fatalf("unexpected path value: %#v", v)
	}

	v, err = extractRequestField(r, "remote_addr")
	if err != nil {
		t.Fatalf("remote addr error: %v", err)
	}
	if v != "1.2.3.4:1234" {
		t.Fatalf("unexpected remote_addr value: %#v", v)
	}
}

func TestExtractRequestField_BodyRestored(t *testing.T) {
	r := &http.Request{Body: io.NopCloser(strings.NewReader("hello")), Method: "POST", URL: &url.URL{Path: "/"}}
	v, err := extractRequestField(r, "body")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != "hello" {
		t.Fatalf("unexpected value: %#v", v)
	}

	// Read again from Body to ensure it was restored
	b, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("failed to read restored body: %v", err)
	}
	if string(b) != "hello" {
		t.Fatalf("restored body mismatch: %s", string(b))
	}
}

func TestLoadConfig_BodyFile(t *testing.T) {
	// Load the test config (uses config/mock-config.yaml in the repo)
	if err := LoadConfig("config/mock-config.yaml"); err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	routes := GetConfig().Routes
	var found bool
	for _, r := range routes {
		if r.Method == "GET" && r.Path == "/api/users" {
			found = true
			m, ok := r.Body.(map[string]interface{})
			if !ok {
				t.Fatalf("expected body to be map, got %#v", r.Body)
			}
			users, ok := m["users"].([]interface{})
			if !ok || len(users) != 2 {
				t.Fatalf("unexpected users: %#v", m["users"])
			}
			break
		}
	}
	if !found {
		t.Fatalf("route /api/users not found in config")
	}
}

func TestHandleFirestoreWrite_MergesRequestFields(t *testing.T) {
	// Setup mock Firestore
	tm := &mockFS{}
	SetFirestoreClient(tm)

	cfg := &WriteConfig{
		Collection:    "mock_coll",
		Document:      "doc1",
		Data:          map[string]interface{}{"static": "sval"},
		RequestFields: []string{"body", "header:X-Req", "query:q"},
	}

	// Build request with JSON body, header, and query
	req := &http.Request{
		Method: "POST",
		URL:    &url.URL{Path: "/api/data", RawQuery: "q=42"},
		Header: http.Header{},
		Body:   io.NopCloser(strings.NewReader(`{"alpha": "beta"}`)),
	}
	req.Header.Set("X-Req", "hval")

	if err := handleFirestoreWrite(context.Background(), cfg, req); err != nil {
		t.Fatalf("write error: %v", err)
	}

	if tm.lastCollection != "mock_coll" || tm.lastDocument != "doc1" {
		t.Fatalf("unexpected collection/doc: %s/%s", tm.lastCollection, tm.lastDocument)
	}

	if tm.lastData["static"] != "sval" {
		t.Fatalf("missing static data: %#v", tm.lastData)
	}

	// Body should be parsed into a map with alpha
	if bodyVal, ok := tm.lastData["body"].(map[string]interface{}); !ok || bodyVal["alpha"] != "beta" {
		t.Fatalf("unexpected body value: %#v", tm.lastData["body"])
	}

	if tm.lastData["X-Req"] != "hval" {
		t.Fatalf("unexpected header value: %#v", tm.lastData["X-Req"])
	}

	if tm.lastData["q"] != "42" {
		t.Fatalf("unexpected query value: %#v", tm.lastData["q"])
	}
}
