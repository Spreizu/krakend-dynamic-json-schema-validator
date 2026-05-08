package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/url"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

type mockRequestWrapper struct {
	params map[string]string
	body   io.ReadCloser
	url    *url.URL
}

func (m *mockRequestWrapper) Params() map[string]string    { return m.params }
func (m *mockRequestWrapper) Headers() map[string][]string { return nil }
func (m *mockRequestWrapper) Body() io.ReadCloser          { return m.body }
func (m *mockRequestWrapper) Method() string               { return "POST" }
func (m *mockRequestWrapper) URL() *url.URL {
	if m.url != nil {
		return m.url
	}
	return &url.URL{Scheme: "http", Host: "localhost"}
}
func (m *mockRequestWrapper) Query() url.Values { return nil }
func (m *mockRequestWrapper) Path() string      { return "/" }

func TestValidation_ValidBody(t *testing.T) {
	schema := compileTestSchema(t, simpleSchema)
	req := &mockRequestWrapper{
		params: map[string]string{"id": "1"},
		body:   io.NopCloser(strings.NewReader(`{"name": "Alice"}`)),
	}

	body, err := validateBody(req, schema)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if body == nil {
		t.Fatal("expected body reader, got nil")
	}

	read, _ := io.ReadAll(body)
	if string(read) != `{"name": "Alice"}` {
		t.Errorf("body not preserved: got %q", string(read))
	}
}

func TestValidation_InvalidBody(t *testing.T) {
	schema := compileTestSchema(t, simpleSchema)
	req := &mockRequestWrapper{
		params: map[string]string{"id": "1"},
		body:   io.NopCloser(strings.NewReader(`{"age": 30}`)),
	}

	_, err := validateBody(req, schema)
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
	if !strings.Contains(err.Error(), "validation failed") {
		t.Errorf("error should mention validation: %v", err)
	}
}

func TestValidation_EmptyBody(t *testing.T) {
	schema := compileTestSchema(t, simpleSchema)
	req := &mockRequestWrapper{
		params: map[string]string{"id": "1"},
		body:   io.NopCloser(strings.NewReader("")),
	}

	_, err := validateBody(req, schema)
	if err == nil {
		t.Fatal("expected error for empty body, got nil")
	}
	if !strings.Contains(err.Error(), "empty request body") {
		t.Errorf("error should mention empty body: %v", err)
	}
}

func TestValidation_InvalidJSON(t *testing.T) {
	schema := compileTestSchema(t, simpleSchema)
	req := &mockRequestWrapper{
		params: map[string]string{"id": "1"},
		body:   io.NopCloser(strings.NewReader("not json")),
	}

	_, err := validateBody(req, schema)
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
	if !strings.Contains(err.Error(), "invalid JSON") {
		t.Errorf("error should mention invalid JSON: %v", err)
	}
}

const benchSchema = `{
	"$schema": "https://json-schema.org/draft/2020-12/schema",
	"type": "object",
	"properties": {
		"name":  {"type": "string"},
		"email": {"type": "string", "format": "email"},
		"age":   {"type": "integer", "minimum": 0},
		"role":  {"type": "string", "enum": ["admin","user","guest"]},
		"active": {"type": "boolean"}
	},
	"required": ["name","email","age","role"]
}`

const benchBody = `{"name":"Alice Smith","email":"alice@example.com","age":30,"role":"admin","active":true}`

func BenchmarkValidateBody(b *testing.B) {
	schema := compileTestSchemaB(b, benchSchema)
	body := []byte(benchBody)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := &mockRequestWrapper{
			params: map[string]string{},
			body:   io.NopCloser(bytes.NewReader(body)),
		}
		if _, err := validateBody(req, schema); err != nil {
			b.Fatal(err)
		}
	}
}

func compileTestSchemaB(b *testing.B, schemaJSON string) *jsonschema.Schema {
	b.Helper()
	var doc interface{}
	if err := json.Unmarshal([]byte(schemaJSON), &doc); err != nil {
		b.Fatalf("parsing bench schema: %v", err)
	}
	c := jsonschema.NewCompiler()
	c.AssertFormat()
	if err := c.AddResource("test://bench.json", doc); err != nil {
		b.Fatalf("adding bench schema: %v", err)
	}
	s, err := c.Compile("test://bench.json")
	if err != nil {
		b.Fatalf("compiling bench schema: %v", err)
	}
	return s
}
