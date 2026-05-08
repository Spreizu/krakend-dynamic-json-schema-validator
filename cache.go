package main

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"golang.org/x/sync/singleflight"
)

type cacheEntry struct {
	schema *jsonschema.Schema
	etag   string
	expiry time.Time
}

// SchemaCache stores compiled JSON schemas with TTL and ETag support.
type SchemaCache struct {
	mu      sync.RWMutex
	entries map[string]cacheEntry
	group   singleflight.Group
}

func NewSchemaCache() *SchemaCache {
	return &SchemaCache{entries: make(map[string]cacheEntry)}
}

// Get returns the compiled schema if present and not expired.
// Returns nil for missing or expired entries (expired entries kept for ETag revalidation).
func (c *SchemaCache) Get(url string) *jsonschema.Schema {
	c.mu.RLock()
	entry, ok := c.entries[url]
	c.mu.RUnlock()

	if !ok {
		return nil
	}

	if time.Now().Before(entry.expiry) {
		return entry.schema
	}
	return nil
}

// GetETag returns the ETag of an entry regardless of expiry status.
// Returns empty string if no entry exists.
func (c *SchemaCache) GetETag(url string) string {
	c.mu.RLock()
	entry, ok := c.entries[url]
	c.mu.RUnlock()

	if !ok {
		return ""
	}
	return entry.etag
}

// IsExpired returns true if an entry exists for the URL and its TTL has expired.
func (c *SchemaCache) IsExpired(url string) bool {
	c.mu.RLock()
	entry, ok := c.entries[url]
	c.mu.RUnlock()

	return ok && time.Now().After(entry.expiry)
}

// Put stores a compiled schema with its ETag and TTL.
func (c *SchemaCache) Put(url string, schema *jsonschema.Schema, etag string, ttl time.Duration) {
	c.mu.Lock()
	c.entries[url] = cacheEntry{
		schema: schema,
		etag:   etag,
		expiry: time.Now().Add(ttl),
	}
	c.mu.Unlock()
}

// ExtendTTL extends the expiry of an existing cache entry.
func (c *SchemaCache) ExtendTTL(url string, ttl time.Duration) {
	c.mu.Lock()
	if entry, ok := c.entries[url]; ok {
		entry.expiry = time.Now().Add(ttl)
		c.entries[url] = entry
	}
	c.mu.Unlock()
}

// Remove deletes an entry from the cache.
func (c *SchemaCache) Remove(url string) {
	c.mu.Lock()
	delete(c.entries, url)
	c.mu.Unlock()
}

// GetOrFetch returns the cached schema or fetches it using singleflight.
func (c *SchemaCache) GetOrFetch(ctx context.Context, schemaURL string, client *http.Client, ttl time.Duration) (*jsonschema.Schema, error) {
	// Fast path: fresh cache hit
	if schema := c.Get(schemaURL); schema != nil {
		return schema, nil
	}

	// Singleflight: coalesce concurrent fetches for the same URL
	v, err, _ := c.group.Do(schemaURL, func() (interface{}, error) {
		// Double-check cache after winning the race
		if schema := c.Get(schemaURL); schema != nil {
			return schema, nil
		}

		// Recalculate etag inside singleflight
		var innerEtag string
		if c.IsExpired(schemaURL) {
			innerEtag = c.GetETag(schemaURL)
		}

		schema, newEtag, fetchErr := fetchAndCompileSchema(ctx, schemaURL, client, innerEtag)
		if fetchErr != nil {
			// Remove stale entry on fetch failure
			c.Remove(schemaURL)
			return nil, fetchErr
		}

		if schema == nil && newEtag == "" {
			// 304 Not Modified — extend TTL, keep existing schema
			c.ExtendTTL(schemaURL, ttl)
			if s := c.Get(schemaURL); s != nil {
				return s, nil
			}
			return nil, fmt.Errorf("cache inconsistency after 304")
		}

		c.Put(schemaURL, schema, newEtag, ttl)
		return schema, nil
	})

	if err != nil {
		return nil, err
	}
	return v.(*jsonschema.Schema), nil
}
