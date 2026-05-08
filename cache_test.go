package main

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func compileTestSchema(t *testing.T, schemaJSON string) *jsonschema.Schema {
	t.Helper()
	var doc interface{}
	if err := json.Unmarshal([]byte(schemaJSON), &doc); err != nil {
		t.Fatalf("parsing test schema: %v", err)
	}
	c := jsonschema.NewCompiler()
	c.AssertFormat()
	if err := c.AddResource("test://schema.json", doc); err != nil {
		t.Fatalf("compiling test schema: %v", err)
	}
	s, err := c.Compile("test://schema.json")
	if err != nil {
		t.Fatalf("compiling test schema: %v", err)
	}
	return s
}

const simpleSchema = `{
	"$schema": "https://json-schema.org/draft/2020-12/schema",
	"type": "object",
	"properties": {
		"name": {"type": "string"}
	},
	"required": ["name"]
}`

func TestCacheHit(t *testing.T) {
	cache := NewSchemaCache()
	schema := compileTestSchema(t, simpleSchema)
	cache.Put("http://example.com/schema", schema, "etag1", 5*time.Minute)

	got := cache.Get("http://example.com/schema")
	if got == nil {
		t.Fatal("expected cache hit, got nil")
	}
}

func TestCacheMiss(t *testing.T) {
	cache := NewSchemaCache()
	got := cache.Get("http://example.com/schema")
	if got != nil {
		t.Fatal("expected cache miss, got non-nil")
	}
}

func TestCacheTTLExpiry(t *testing.T) {
	cache := NewSchemaCache()
	schema := compileTestSchema(t, simpleSchema)
	cache.Put("http://example.com/schema", schema, "etag1", 1*time.Nanosecond)

	time.Sleep(10 * time.Millisecond)

	got := cache.Get("http://example.com/schema")
	if got != nil {
		t.Fatal("expected nil after TTL expiry, got non-nil")
	}
}

func TestCacheIsExpired(t *testing.T) {
	cache := NewSchemaCache()
	schema := compileTestSchema(t, simpleSchema)
	cache.Put("http://example.com/schema", schema, "etag1", 1*time.Nanosecond)

	time.Sleep(10 * time.Millisecond)

	if !cache.IsExpired("http://example.com/schema") {
		t.Fatal("expected entry to be expired")
	}
}

func TestCacheGetETag(t *testing.T) {
	cache := NewSchemaCache()
	schema := compileTestSchema(t, simpleSchema)
	cache.Put("http://example.com/schema", schema, "etag1", 5*time.Minute)

	etag := cache.GetETag("http://example.com/schema")
	if etag != "etag1" {
		t.Errorf("expected etag1, got %q", etag)
	}
}

func TestCacheGetETag_NotFound(t *testing.T) {
	cache := NewSchemaCache()
	etag := cache.GetETag("http://example.com/schema")
	if etag != "" {
		t.Errorf("expected empty etag, got %q", etag)
	}
}

func TestCacheExtendTTL(t *testing.T) {
	cache := NewSchemaCache()
	schema := compileTestSchema(t, simpleSchema)
	cache.Put("http://example.com/schema", schema, "etag1", 1*time.Nanosecond)

	time.Sleep(10 * time.Millisecond)

	cache.ExtendTTL("http://example.com/schema", 5*time.Minute)

	got := cache.Get("http://example.com/schema")
	if got == nil {
		t.Fatal("expected cache hit after TTL extension, got nil")
	}
}

func TestCacheConcurrentAccess(t *testing.T) {
	cache := NewSchemaCache()
	schema := compileTestSchema(t, simpleSchema)

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := "http://example.com/schema"
			if i%2 == 0 {
				cache.Put(key, schema, "etag", 5*time.Minute)
			} else {
				cache.Get(key)
			}
		}(i)
	}
	wg.Wait()
}

func TestCacheRemove(t *testing.T) {
	cache := NewSchemaCache()
	schema := compileTestSchema(t, simpleSchema)
	cache.Put("http://example.com/schema", schema, "etag1", 5*time.Minute)
	cache.Remove("http://example.com/schema")

	if cache.Get("http://example.com/schema") != nil {
		t.Fatal("expected nil after remove")
	}
}

func BenchmarkCacheGetOrFetch_Hit(b *testing.B) {
	cache := NewSchemaCache()
	schema := compileTestSchemaB(b, simpleSchema)
	cache.Put("http://example.com/schema", schema, "etag1", 5*time.Minute)
	client := defaultHTTPClient

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := cache.GetOrFetch(context.Background(), "http://example.com/schema", client, 5*time.Minute); err != nil {
			b.Fatal(err)
		}
	}
}
