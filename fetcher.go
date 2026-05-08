package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

var defaultHTTPClient = &http.Client{Timeout: 30 * time.Second}

// fetchAndCompileSchema fetches a JSON schema from the given URL and compiles it.
// Returns the compiled schema, the ETag (if any), and any error.
// If the server returns 304 Not Modified, returns nil schema, empty etag, and nil error
// (caller should keep the existing cache entry).
func fetchAndCompileSchema(ctx context.Context, schemaURL string, client *http.Client, ifNoneMatch string) (*jsonschema.Schema, string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", schemaURL, nil)
	if err != nil {
		return nil, "", fmt.Errorf("creating request: %w", err)
	}

	if ifNoneMatch != "" {
		req.Header.Set("If-None-Match", ifNoneMatch)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("fetching schema: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotModified {
		return nil, "", nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("schema endpoint returned %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("reading schema body: %w", err)
	}

	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()

	var doc interface{}
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, "", fmt.Errorf("parsing schema JSON: %w", err)
	}

	if err := compiler.AddResource(schemaURL, doc); err != nil {
		return nil, "", fmt.Errorf("adding schema resource: %w", err)
	}

	schema, err := compiler.Compile(schemaURL)
	if err != nil {
		return nil, "", fmt.Errorf("compiling schema: %w", err)
	}

	etag := resp.Header.Get("ETag")
	return schema, etag, nil
}
