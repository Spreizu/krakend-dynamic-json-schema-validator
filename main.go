package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/luraproject/lura/v2/logging"
)

type registerer string

const (
	pluginName = "dynamic-json-schema-validator"
	defaultTTL = 5 * time.Minute
)

var ModifierRegisterer = registerer(pluginName)

// LoggerRegisterer — optional, receives lura's logger.
func (r registerer) RegisterLogger(v interface{}) {
	if l, ok := v.(logging.Logger); ok {
		logger = l
	}
}

// nopLogger is a silent no-op that satisfies logging.Logger.
// Used as the default so modifierFactory works without RegisterLogger.
type nopLogger struct{}

func (nopLogger) Debug(v ...interface{})    {}
func (nopLogger) Info(v ...interface{})     {}
func (nopLogger) Warning(v ...interface{})  {}
func (nopLogger) Error(v ...interface{})    {}
func (nopLogger) Critical(v ...interface{}) {}
func (nopLogger) Fatal(v ...interface{})    {}

var logger logging.Logger = nopLogger{}

func (r registerer) RegisterModifiers(f func(
	name string,
	modifierFactory func(map[string]interface{}) func(interface{}) (interface{}, error),
	appliesToRequest bool,
	appliesToResponse bool,
)) {
	f(string(r), r.modifierFactory, true, false)
}

func main() {}

// ContextAware is an optional interface that request inputs may implement
// to propagate a context (e.g. for cancellation/timeouts).
type ContextAware interface {
	Context() context.Context
}

func (r registerer) modifierFactory(cfg map[string]interface{}) func(interface{}) (interface{}, error) {
	parsed, err := parseConfig(cfg)
	if err != nil {
		logger.Debug(fmt.Sprintf("[%s] config error: %v", pluginName, err))
		return func(_ interface{}) (interface{}, error) { return nil, err }
	}

	cache := NewSchemaCache()
	client := defaultHTTPClient

	return func(input interface{}) (interface{}, error) {
		req, ok := input.(RequestWrapper)
		if !ok {
			return nil, fmt.Errorf("[%s] unexpected request type %T", pluginName, input)
		}

		ctx := context.Background()
		if ca, ok := input.(ContextAware); ok {
			ctx = ca.Context()
		}

		// Resolve template
		resolvedPath, err := resolveTemplate(parsed.SchemaURLTemplate, req.Params())
		if err != nil {
			return nil, fmt.Errorf("[%s] template resolution failed: %w", pluginName, err)
		}

		// Build full schema URL from configured host + resolved path
		schemaURL := parsed.SchemaHost + resolvedPath

		// Fetch or get cached schema
		schema, err := cache.GetOrFetch(ctx, schemaURL, client, parsed.CacheTTL)
		if err != nil {
			return nil, fmt.Errorf("[%s] schema fetch failed: %w", pluginName, err)
		}

		// Validate body
		body, err := validateBody(req, schema)
		if err != nil {
			return nil, validationError{err}
		}

		return &modifiedRequest{RequestWrapper: req, body: body}, nil
	}
}

// RequestWrapper duck-types lura's proxy.RequestWrapper.
type RequestWrapper interface {
	Params() map[string]string
	Headers() map[string][]string
	Body() io.ReadCloser
	Method() string
	URL() *url.URL
	Query() url.Values
	Path() string
}

type modifiedRequest struct {
	RequestWrapper
	body io.ReadCloser
}

func (m *modifiedRequest) Body() io.ReadCloser { return m.body }

// validationError implements lura's responseError interface so KrakenD
// returns 400 Bad Request instead of 500 Internal Server Error.
type validationError struct{ error }

func (validationError) StatusCode() int { return http.StatusBadRequest }

// config holds the plugin configuration.
type config struct {
	SchemaHost        string
	SchemaURLTemplate string
	CacheTTL          time.Duration
}

func parseConfig(raw map[string]interface{}) (config, error) {
	// Extract from plugin-specific key first
	extra, _ := raw[pluginName].(map[string]interface{})
	if extra == nil {
		extra = raw
	}

	tmpl, _ := extra["schema_url_template"].(string)
	if tmpl == "" {
		return config{}, fmt.Errorf("missing required field: schema_url_template")
	}

	host, _ := extra["schema_host"].(string)
	if host == "" {
		return config{}, fmt.Errorf("missing required field: schema_host")
	}

	ttl := defaultTTL
	if raw, ok := extra["cache_ttl"].(string); ok && raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return config{}, fmt.Errorf("invalid cache_ttl %q: %w", raw, err)
		}
		ttl = d
	}

	return config{SchemaHost: host, SchemaURLTemplate: tmpl, CacheTTL: ttl}, nil
}

// resolveTemplate replaces {param} placeholders with values from params.
func resolveTemplate(tmpl string, params map[string]string) (string, error) {
	var missing []string
	result := tmpl

	for {
		start := strings.Index(result, "{")
		if start == -1 {
			break
		}
		end := strings.Index(result[start:], "}")
		if end == -1 {
			break
		}
		end += start
		key := result[start+1 : end]
		lookupKey := strings.ToUpper(key[:1]) + key[1:]
		val, ok := params[lookupKey]
		if !ok {
			missing = append(missing, key)
			// Remove this placeholder and continue checking the rest
			result = result[:start] + result[end+1:]
			continue
		}
		result = result[:start] + val + result[end+1:]
	}

	if len(missing) > 0 {
		return "", fmt.Errorf("missing path parameters: %s", strings.Join(missing, ", "))
	}
	return result, nil
}

// contextKey is unexported to avoid collisions.
type contextKey string

// NewContext returns a context with schema URL for downstream use.
func NewContext(ctx context.Context, schemaURL string) context.Context {
	return context.WithValue(ctx, contextKey("schemaURL"), schemaURL)
}
