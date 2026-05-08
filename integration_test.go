package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

const testSchema = `{
	"$schema": "https://json-schema.org/draft/2020-12/schema",
	"type": "object",
	"properties": {
		"name": {"type": "string"},
		"email": {"type": "string", "format": "email"}
	},
	"required": ["name", "email"],
	"additionalProperties": false
}`

func TestIntegration_EndToEnd(t *testing.T) {
	// Mock schema server
	schemaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("ETag", `"schema-v1"`)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(testSchema))
	}))
	defer schemaServer.Close()

	schemaURL, _ := url.Parse(schemaServer.URL)
	modifier := registerer(pluginName).modifierFactory(map[string]interface{}{
		"schema_url_template": "/forms/{id}/schema",
		"schema_host":         schemaServer.URL,
		"cache_ttl":           "10m",
	})

	// Valid body
	t.Run("valid request body", func(t *testing.T) {
		req := &mockRequestWrapper{
			params: map[string]string{"Id": "42"},
			body:   io.NopCloser(strings.NewReader(`{"name": "Alice", "email": "alice@example.com"}`)),
			url:    schemaURL,
		}

		result, err := modifier(req)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		mr, ok := result.(*modifiedRequest)
		if !ok {
			t.Fatal("expected *modifiedRequest")
		}
		body, _ := io.ReadAll(mr.Body())
		if !strings.Contains(string(body), "Alice") {
			t.Errorf("body not preserved: %s", string(body))
		}
	})

	// Invalid body — missing email
	t.Run("invalid request body", func(t *testing.T) {
		req := &mockRequestWrapper{
			params: map[string]string{"Id": "42"},
			body:   io.NopCloser(strings.NewReader(`{"name": "Alice"}`)),
			url:    schemaURL,
		}

		_, err := modifier(req)
		if err == nil {
			t.Fatal("expected validation error")
		}
		if !strings.Contains(err.Error(), "validation failed") {
			t.Errorf("error should mention validation: %v", err)
		}
	})

	// Empty body
	t.Run("empty body", func(t *testing.T) {
		req := &mockRequestWrapper{
			params: map[string]string{"Id": "42"},
			body:   io.NopCloser(strings.NewReader("")),
			url:    schemaURL,
		}

		_, err := modifier(req)
		if err == nil {
			t.Fatal("expected error for empty body")
		}
	})
}

func TestIntegration_CacheHit(t *testing.T) {
	fetchCount := 0
	schemaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fetchCount++
		w.Header().Set("ETag", `"v1"`)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(testSchema))
	}))
	defer schemaServer.Close()

	schemaURL, _ := url.Parse(schemaServer.URL)
	modifier := registerer(pluginName).modifierFactory(map[string]interface{}{
		"schema_url_template": "/forms/{id}/schema",
		"schema_host":         schemaServer.URL,
		"cache_ttl":           "10m",
	})

	body := `{"name": "Alice", "email": "alice@example.com"}`

	// First request — cache miss
	req1 := &mockRequestWrapper{
		params: map[string]string{"Id": "1"},
		body:   io.NopCloser(strings.NewReader(body)),
		url:    schemaURL,
	}
	if _, err := modifier(req1); err != nil {
		t.Fatalf("request 1 failed: %v", err)
	}

	// Second request — should hit cache
	req2 := &mockRequestWrapper{
		params: map[string]string{"Id": "1"},
		body:   io.NopCloser(strings.NewReader(body)),
		url:    schemaURL,
	}
	if _, err := modifier(req2); err != nil {
		t.Fatalf("request 2 failed: %v", err)
	}

	if fetchCount != 1 {
		t.Errorf("expected 1 fetch, got %d", fetchCount)
	}
}

func TestIntegration_ETag304(t *testing.T) {
	fetchCount := 0
	var lastIfNoneMatch string
	schemaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fetchCount++
		lastIfNoneMatch = r.Header.Get("If-None-Match")
		if lastIfNoneMatch == `"v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(testSchema))
	}))
	defer schemaServer.Close()

	schemaURL, _ := url.Parse(schemaServer.URL)
	modifier := registerer(pluginName).modifierFactory(map[string]interface{}{
		"schema_url_template": "/forms/{id}/schema",
		"schema_host":         schemaServer.URL,
		"cache_ttl":           "1ms",
	})

	body := `{"name": "Alice", "email": "alice@example.com"}`

	// First request
	req1 := &mockRequestWrapper{
		params: map[string]string{"Id": "1"},
		body:   io.NopCloser(strings.NewReader(body)),
		url:    schemaURL,
	}
	if _, err := modifier(req1); err != nil {
		t.Fatalf("request 1 failed: %v", err)
	}

	// Wait for TTL expiry
	time.Sleep(50 * time.Millisecond)

	// Second request — should trigger 304
	req2 := &mockRequestWrapper{
		params: map[string]string{"Id": "1"},
		body:   io.NopCloser(strings.NewReader(body)),
		url:    schemaURL,
	}
	if _, err := modifier(req2); err != nil {
		t.Fatalf("request 2 failed: %v", err)
	}

	if fetchCount != 2 {
		t.Errorf("expected 2 fetches (initial + revalidation), got %d", fetchCount)
	}
	if lastIfNoneMatch != `"v1"` {
		t.Errorf("expected If-None-Match header, got %q", lastIfNoneMatch)
	}
}

func TestIntegration_SchemaFetchFailure(t *testing.T) {
	schemaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer schemaServer.Close()

	schemaURL, _ := url.Parse(schemaServer.URL)
	modifier := registerer(pluginName).modifierFactory(map[string]interface{}{
		"schema_url_template": "/forms/{id}/schema",
		"schema_host":         schemaServer.URL,
	})

	req := &mockRequestWrapper{
		params: map[string]string{"Id": "1"},
		body:   io.NopCloser(strings.NewReader(`{"name": "Alice"}`)),
		url:    schemaURL,
	}

	_, err := modifier(req)
	if err == nil {
		t.Fatal("expected error for schema fetch failure")
	}
	if !strings.Contains(err.Error(), "schema fetch failed") {
		t.Errorf("error should mention schema fetch: %v", err)
	}
}

func TestIntegration_FieldLevelErrors(t *testing.T) {
	schemaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		schema := map[string]interface{}{
			"$schema": "https://json-schema.org/draft/2020-12/schema",
			"type":    "object",
			"properties": map[string]interface{}{
				"name": map[string]interface{}{
					"type": "string",
				},
				"age": map[string]interface{}{
					"type": "integer",
				},
			},
			"required":             []string{"name", "age"},
			"additionalProperties": false,
		}
		b, _ := json.Marshal(schema)
		w.Write(b)
	}))
	defer schemaServer.Close()

	schemaURL, _ := url.Parse(schemaServer.URL)
	modifier := registerer(pluginName).modifierFactory(map[string]interface{}{
		"schema_url_template": "/forms/{id}/schema",
		"schema_host":         schemaServer.URL,
		"cache_ttl":           "10m",
	})

	req := &mockRequestWrapper{
		params: map[string]string{"Id": "1"},
		body:   io.NopCloser(strings.NewReader(fmt.Sprintf(`{"name": 123, "extra": true}`))),
		url:    schemaURL,
	}

	_, err := modifier(req)
	if err == nil {
		t.Fatal("expected validation error")
	}
	errMsg := err.Error()
	if !strings.Contains(errMsg, "validation failed") {
		t.Errorf("should mention validation: %s", errMsg)
	}
}
