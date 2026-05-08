package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

type validationTest struct {
	name          string
	schemaJSON    string
	body          string
	wantValid     bool
	errorContains []string
}

func runValidationTests(t *testing.T, schemaJSON string, tests []validationTest) {
	t.Helper()
	schema := compileTestSchema(t, schemaJSON)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			validateOne(t, schema, tc)
		})
	}
}

func validateOne(t *testing.T, schema *jsonschema.Schema, tc validationTest) {
	t.Helper()
	req := &mockRequestWrapper{
		params: map[string]string{},
		body:   io.NopCloser(strings.NewReader(tc.body)),
	}
	_, err := validateBody(req, schema)
	if tc.wantValid {
		if err != nil {
			t.Fatalf("expected valid, got error: %v", err)
		}
	} else {
		if err == nil {
			t.Fatal("expected validation error, got nil")
		}
		errMsg := err.Error()
		for _, substr := range tc.errorContains {
			if !strings.Contains(errMsg, substr) {
				t.Errorf("error %q\nshould contain %q", errMsg, substr)
			}
		}
	}
}

func compileSchemaViaHTTP(t *testing.T, schemaJSON string) *jsonschema.Schema {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(schemaJSON))
	}))
	t.Cleanup(srv.Close)
	schema, _, err := fetchAndCompileSchema(context.Background(), srv.URL, srv.Client(), "")
	if err != nil {
		t.Fatalf("compileSchemaViaHTTP: %v", err)
	}
	return schema
}

// 4.1 Type keywords
func TestSchemaValidation_TypeKeywords(t *testing.T) {
	tests := []validationTest{
		{
			name: "string type accepts string", schemaJSON: `{"properties":{"v":{"type":"string"}}}`,
			body: `{"v":"hello"}`, wantValid: true,
		},
		{
			name: "string type rejects number", schemaJSON: `{"properties":{"v":{"type":"string"}}}`,
			body: `{"v":123}`, wantValid: false, errorContains: []string{"/v", "got number"},
		},
		{
			name: "number type accepts integer", schemaJSON: `{"properties":{"v":{"type":"number"}}}`,
			body: `{"v":42}`, wantValid: true,
		},
		{
			name: "number type accepts float", schemaJSON: `{"properties":{"v":{"type":"number"}}}`,
			body: `{"v":3.14}`, wantValid: true,
		},
		{
			name: "number type rejects string", schemaJSON: `{"properties":{"v":{"type":"number"}}}`,
			body: `{"v":"x"}`, wantValid: false, errorContains: []string{"/v", "got string"},
		},
		{
			name: "integer type accepts integer", schemaJSON: `{"properties":{"v":{"type":"integer"}}}`,
			body: `{"v":5}`, wantValid: true,
		},
		{
			name: "integer type rejects float", schemaJSON: `{"properties":{"v":{"type":"integer"}}}`,
			body: `{"v":1.5}`, wantValid: false, errorContains: []string{"/v", "got number"},
		},
		{
			name: "boolean type accepts boolean", schemaJSON: `{"properties":{"v":{"type":"boolean"}}}`,
			body: `{"v":true}`, wantValid: true,
		},
		{
			name: "boolean type rejects string", schemaJSON: `{"properties":{"v":{"type":"boolean"}}}`,
			body: `{"v":"true"}`, wantValid: false, errorContains: []string{"/v", "got string"},
		},
		{
			name: "array type accepts array", schemaJSON: `{"properties":{"v":{"type":"array"}}}`,
			body: `{"v":[1,2]}`, wantValid: true,
		},
		{
			name: "array type rejects object", schemaJSON: `{"properties":{"v":{"type":"array"}}}`,
			body: `{"v":{}}`, wantValid: false, errorContains: []string{"/v", "got object"},
		},
		{
			name: "object type accepts object", schemaJSON: `{"properties":{"v":{"type":"object"}}}`,
			body: `{"v":{}}`, wantValid: true,
		},
		{
			name: "object type rejects array", schemaJSON: `{"properties":{"v":{"type":"object"}}}`,
			body: `{"v":[]}`, wantValid: false, errorContains: []string{"/v", "got array"},
		},
		{
			name: "null type accepts null", schemaJSON: `{"properties":{"v":{"type":"null"}}}`,
			body: `{"v":null}`, wantValid: true,
		},
		{
			name: "null type rejects string", schemaJSON: `{"properties":{"v":{"type":"null"}}}`,
			body: `{"v":"x"}`, wantValid: false, errorContains: []string{"/v", "got string"},
		},
		{
			name: "type array string or null accepts string", schemaJSON: `{"type":["string","null"]}`,
			body: `"hello"`, wantValid: true,
		},
		{
			name: "type array string or null accepts null", schemaJSON: `{"type":["string","null"]}`,
			body: `null`, wantValid: true,
		},
		{
			name: "type array string or null rejects number", schemaJSON: `{"type":["string","null"]}`,
			body: `42`, wantValid: false, errorContains: []string{"got number"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			schema := compileTestSchema(t, tc.schemaJSON)
			validateOne(t, schema, tc)
		})
	}
}

// 4.2 Enum and const
func TestSchemaValidation_EnumAndConst(t *testing.T) {
	tests := []validationTest{
		{
			name: "enum accepts valid value",
			schemaJSON: `{"properties":{"color":{"enum":["red","green","blue"]}}}`,
			body: `{"color":"red"}`, wantValid: true,
		},
		{
			name: "enum rejects invalid value",
			schemaJSON: `{"properties":{"color":{"enum":["red","green","blue"]}}}`,
			body: `{"color":"purple"}`, wantValid: false, errorContains: []string{"/color", "value must be one of"},
		},
		{
			name: "enum accepts null",
			schemaJSON: `{"enum":["a",null]}`,
			body: `null`, wantValid: true,
		},
		{
			name: "const accepts matching value",
			schemaJSON: `{"properties":{"version":{"const":2}}}`,
			body: `{"version":2}`, wantValid: true,
		},
		{
			name: "const rejects mismatched value",
			schemaJSON: `{"properties":{"version":{"const":2}}}`,
			body: `{"version":3}`, wantValid: false, errorContains: []string{"/version", "value must"},
		},
		{
			name: "const string accepts match",
			schemaJSON: `{"properties":{"mode":{"const":"live"}}}`,
			body: `{"mode":"live"}`, wantValid: true,
		},
		{
			name: "const null accepts null",
			schemaJSON: `{"const":null}`,
			body: `null`, wantValid: true,
		},
		{
			name: "const object accepts matching object",
			schemaJSON: `{"properties":{"cfg":{"const":{"a":1,"b":2}}}}`,
			body: `{"cfg":{"a":1,"b":2}}`, wantValid: true,
		},
		{
			name: "const object rejects different object",
			schemaJSON: `{"properties":{"cfg":{"const":{"a":1}}}}`,
			body: `{"cfg":{"a":2}}`, wantValid: false, errorContains: []string{"/cfg", "'const'"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			schema := compileTestSchema(t, tc.schemaJSON)
			validateOne(t, schema, tc)
		})
	}
}

// 4.3 Numeric keywords
func TestSchemaValidation_NumericKeywords(t *testing.T) {
	tests := []validationTest{
		{
			name: "multipleOf accepts multiple",
			schemaJSON: `{"properties":{"qty":{"type":"integer","multipleOf":5}}}`,
			body: `{"qty":15}`, wantValid: true,
		},
		{
			name: "multipleOf rejects non-multiple",
			schemaJSON: `{"properties":{"qty":{"type":"integer","multipleOf":5}}}`,
			body: `{"qty":13}`, wantValid: false, errorContains: []string{"/qty", "multipleOf"},
		},
		{
			name: "minimum accepts equal",
			schemaJSON: `{"properties":{"age":{"type":"integer","minimum":0}}}`,
			body: `{"age":0}`, wantValid: true,
		},
		{
			name: "minimum rejects below",
			schemaJSON: `{"properties":{"age":{"type":"integer","minimum":0}}}`,
			body: `{"age":-1}`, wantValid: false, errorContains: []string{"/age", "minimum"},
		},
		{
			name: "maximum accepts equal",
			schemaJSON: `{"properties":{"score":{"type":"number","maximum":100}}}`,
			body: `{"score":100}`, wantValid: true,
		},
		{
			name: "maximum rejects above",
			schemaJSON: `{"properties":{"score":{"type":"number","maximum":100}}}`,
			body: `{"score":101}`, wantValid: false, errorContains: []string{"/score", "maximum"},
		},
		{
			name: "exclusiveMinimum accepts above",
			schemaJSON: `{"properties":{"age":{"type":"integer","exclusiveMinimum":0}}}`,
			body: `{"age":1}`, wantValid: true,
		},
		{
			name: "exclusiveMinimum rejects boundary",
			schemaJSON: `{"properties":{"age":{"type":"integer","exclusiveMinimum":0}}}`,
			body: `{"age":0}`, wantValid: false, errorContains: []string{"/age", "exclusiveMinimum"},
		},
		{
			name: "exclusiveMaximum accepts below",
			schemaJSON: `{"properties":{"val":{"type":"number","exclusiveMaximum":10}}}`,
			body: `{"val":9.9}`, wantValid: true,
		},
		{
			name: "exclusiveMaximum rejects boundary",
			schemaJSON: `{"properties":{"val":{"type":"number","exclusiveMaximum":10}}}`,
			body: `{"val":10}`, wantValid: false, errorContains: []string{"/val", "exclusiveMaximum"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			schema := compileTestSchema(t, tc.schemaJSON)
			validateOne(t, schema, tc)
		})
	}
}

// 4.4 String keywords
func TestSchemaValidation_StringKeywords(t *testing.T) {
	tests := []validationTest{
		{
			name: "minLength accepts sufficient length",
			schemaJSON: `{"properties":{"name":{"type":"string","minLength":2}}}`,
			body: `{"name":"AB"}`, wantValid: true,
		},
		{
			name: "minLength rejects short string",
			schemaJSON: `{"properties":{"name":{"type":"string","minLength":2}}}`,
			body: `{"name":"A"}`, wantValid: false, errorContains: []string{"/name", "minLength"},
		},
		{
			name: "maxLength accepts within limit",
			schemaJSON: `{"properties":{"name":{"type":"string","maxLength":5}}}`,
			body: `{"name":"hello"}`, wantValid: true,
		},
		{
			name: "maxLength rejects too long",
			schemaJSON: `{"properties":{"name":{"type":"string","maxLength":5}}}`,
			body: `{"name":"toolong"}`, wantValid: false, errorContains: []string{"/name", "maxLength"},
		},
		{
			name: "pattern accepts matching string",
			schemaJSON: `{"properties":{"code":{"type":"string","pattern":"^[A-Z]{3}-\\d{4}$"}}}`,
			body: `{"code":"ABC-1234"}`, wantValid: true,
		},
		{
			name: "pattern rejects non-matching string",
			schemaJSON: `{"properties":{"code":{"type":"string","pattern":"^[A-Z]{3}-\\d{4}$"}}}`,
			body: `{"code":"abc-1234"}`, wantValid: false, errorContains: []string{"/code", "does not match pattern"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			schema := compileTestSchema(t, tc.schemaJSON)
			validateOne(t, schema, tc)
		})
	}
}

// 4.5 Array keywords
func TestSchemaValidation_ArrayKeywords(t *testing.T) {
	tests := []validationTest{
		{
			name: "prefixItems accepts matching types",
			schemaJSON: `{"type":"array","prefixItems":[{"type":"string"},{"type":"integer"}]}`,
			body: `["hello",42]`, wantValid: true,
		},
		{
			name: "prefixItems rejects type mismatch at index",
			schemaJSON: `{"type":"array","prefixItems":[{"type":"string"},{"type":"integer"}]}`,
			body: `["hello","world"]`, wantValid: false, errorContains: []string{"/1", "got string"},
		},
		{
			name: "items true accepts additional items",
			schemaJSON: `{"type":"array","prefixItems":[{"type":"string"}],"items":true}`,
			body: `["hello","extra"]`, wantValid: true,
		},
		{
			name: "items false rejects additional items",
			schemaJSON: `{"type":"array","prefixItems":[{"type":"string"}],"items":false}`,
			body: `["hello","extra"]`, wantValid: false,
			errorContains: []string{"false schema"},
		},
		{
			name: "items schema validates additional items",
			schemaJSON: `{"type":"array","prefixItems":[{"type":"string"}],"items":{"type":"integer"}}`,
			body: `["hello",42]`, wantValid: true,
		},
		{
			name: "items schema rejects invalid additional item",
			schemaJSON: `{"type":"array","items":{"type":"integer"}}`,
			body: `["not-int"]`, wantValid: false, errorContains: []string{"got string", "want integer"},
		},
		{
			name: "minItems accepts sufficient items",
			schemaJSON: `{"type":"array","minItems":2}`,
			body: `[1,2]`, wantValid: true,
		},
		{
			name: "minItems rejects too few",
			schemaJSON: `{"type":"array","minItems":2}`,
			body: `[1]`, wantValid: false, errorContains: []string{"minItems"},
		},
		{
			name: "maxItems accepts within limit",
			schemaJSON: `{"type":"array","maxItems":3}`,
			body: `[1,2,3]`, wantValid: true,
		},
		{
			name: "maxItems rejects too many",
			schemaJSON: `{"type":"array","maxItems":3}`,
			body: `[1,2,3,4]`, wantValid: false, errorContains: []string{"maxItems"},
		},
		{
			name: "uniqueItems accepts unique",
			schemaJSON: `{"type":"array","uniqueItems":true}`,
			body: `[1,2,3]`, wantValid: true,
		},
		{
			name: "uniqueItems rejects duplicates",
			schemaJSON: `{"type":"array","uniqueItems":true}`,
			body: `[1,1,2]`, wantValid: false, errorContains: []string{"are equal"},
		},
		{
			name: "contains accepts when match present",
			schemaJSON: `{"type":"array","contains":{"type":"integer"}}`,
			body: `["a",1,"b"]`, wantValid: true,
		},
		{
			name: "contains rejects when no match",
			schemaJSON: `{"type":"array","contains":{"type":"integer"}}`,
			body: `["a","b"]`, wantValid: false, errorContains: []string{"contains"},
		},
		{
			name: "minContains enforces minimum matches",
			schemaJSON: `{"type":"array","contains":{"type":"integer"},"minContains":2}`,
			body: `[1,"a"]`, wantValid: false, errorContains: []string{"min 2"},
		},
		{
			name: "minContains passes with enough matches",
			schemaJSON: `{"type":"array","contains":{"type":"integer"},"minContains":2}`,
			body: `[1,2,"a"]`, wantValid: true,
		},
		{
			name: "maxContains enforces maximum matches",
			schemaJSON: `{"type":"array","contains":{"type":"integer"},"maxContains":1}`,
			body: `[1,2,"a"]`, wantValid: false, errorContains: []string{"max 1"},
		},
		{
			name: "maxContains passes within limit",
			schemaJSON: `{"type":"array","contains":{"type":"integer"},"maxContains":3}`,
			body: `[1,2,"a"]`, wantValid: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			schema := compileTestSchema(t, tc.schemaJSON)
			validateOne(t, schema, tc)
		})
	}
}

// 4.6 Object keywords
func TestSchemaValidation_ObjectKeywords(t *testing.T) {
	tests := []validationTest{
		{
			name: "properties accepts valid object",
			schemaJSON: `{"properties":{"name":{"type":"string"},"age":{"type":"integer"}}}`,
			body: `{"name":"Alice","age":30}`, wantValid: true,
		},
		{
			name: "properties rejects wrong type",
			schemaJSON: `{"properties":{"name":{"type":"string"}}}`,
			body: `{"name":123}`, wantValid: false, errorContains: []string{"/name", "got number"},
		},
		{
			name: "required accepts all present",
			schemaJSON: `{"properties":{"a":{"type":"string"},"b":{"type":"string"}},"required":["a","b"]}`,
			body: `{"a":"x","b":"y"}`, wantValid: true,
		},
		{
			name: "required rejects missing property",
			schemaJSON: `{"properties":{"a":{"type":"string"},"b":{"type":"string"}},"required":["a","b"]}`,
			body: `{"a":"x"}`, wantValid: false, errorContains: []string{"missing property"},
		},
		{
			name: "additionalProperties false rejects extra",
			schemaJSON: `{"properties":{"a":{"type":"string"}},"additionalProperties":false}`,
			body: `{"a":"x","extra":"y"}`, wantValid: false, errorContains: []string{"additional properties"},
		},
		{
			name: "additionalProperties schema validates extra",
			schemaJSON: `{"properties":{"a":{"type":"string"}},"additionalProperties":{"type":"integer"}}`,
			body: `{"a":"x","extra":1}`, wantValid: true,
		},
		{
			name: "additionalProperties schema rejects invalid extra",
			schemaJSON: `{"properties":{"a":{"type":"string"}},"additionalProperties":{"type":"integer"}}`,
			body: `{"a":"x","extra":"nope"}`, wantValid: false, errorContains: []string{"/extra"},
		},
		{
			name: "patternProperties validates matching keys",
			schemaJSON: `{"patternProperties":{"^x-":{"type":"string"}}}`,
			body: `{"x-custom":"val"}`, wantValid: true,
		},
		{
			name: "patternProperties rejects invalid type on matching key",
			schemaJSON: `{"patternProperties":{"^x-":{"type":"string"}}}`,
			body: `{"x-custom":123}`, wantValid: false, errorContains: []string{"/x-custom", "got number"},
		},
		{
			name: "propertyNames accepts valid names",
			schemaJSON: `{"propertyNames":{"pattern":"^[a-zA-Z]+$"}}`,
			body: `{"good":"value"}`, wantValid: true,
		},
		{
			name: "propertyNames rejects invalid name",
			schemaJSON: `{"propertyNames":{"pattern":"^[a-zA-Z]+$"}}`,
			body: `{"123bad":"value"}`, wantValid: false, errorContains: []string{"propertyName"},
		},
		{
			name: "dependentRequired triggers when property present",
			schemaJSON: `{"dependentRequired":{"email":["name"]}}`,
			body: `{"email":"a@b.com"}`, wantValid: false, errorContains: []string{"required"},
		},
		{
			name: "dependentRequired passes when dependencies present",
			schemaJSON: `{"dependentRequired":{"email":["name"]}}`,
			body: `{"email":"a@b.com","name":"Alice"}`, wantValid: true,
		},
		{
			name: "dependentRequired does not trigger when key absent",
			schemaJSON: `{"dependentRequired":{"email":["name"]}}`,
			body: `{"name":"Alice"}`, wantValid: true,
		},
		{
			name: "minProperties accepts sufficient count",
			schemaJSON: `{"minProperties":2}`,
			body: `{"a":1,"b":2}`, wantValid: true,
		},
		{
			name: "minProperties rejects too few",
			schemaJSON: `{"minProperties":2}`,
			body: `{"a":1}`, wantValid: false, errorContains: []string{"minProperties"},
		},
		{
			name: "maxProperties accepts within limit",
			schemaJSON: `{"maxProperties":2}`,
			body: `{"a":1,"b":2}`, wantValid: true,
		},
		{
			name: "maxProperties rejects too many",
			schemaJSON: `{"maxProperties":2}`,
			body: `{"a":1,"b":2,"c":3}`, wantValid: false, errorContains: []string{"maxProperties"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			schema := compileTestSchema(t, tc.schemaJSON)
			validateOne(t, schema, tc)
		})
	}
}

// 4.7 Composition keywords
func TestSchemaValidation_CompositionKeywords(t *testing.T) {
	tests := []validationTest{
		{
			name: "allOf passes when all match",
			schemaJSON: `{"allOf":[{"required":["a"]},{"required":["b"]}]}`,
			body: `{"a":1,"b":2}`, wantValid: true,
		},
		{
			name: "allOf fails when one missing",
			schemaJSON: `{"allOf":[{"required":["a"]},{"required":["b"]}]}`,
			body: `{"a":"ok"}`, wantValid: false, errorContains: []string{"allOf", "missing property"},
		},
		{
			name: "anyOf passes when at least one matches",
			schemaJSON: `{"anyOf":[{"type":"string"},{"type":"integer"}]}`,
			body: `"hello"`, wantValid: true,
		},
		{
			name: "anyOf fails when none match",
			schemaJSON: `{"anyOf":[{"type":"string"},{"type":"integer"}]}`,
			body: `true`, wantValid: false, errorContains: []string{"anyOf"},
		},
		{
			name: "oneOf passes when exactly one matches",
			schemaJSON: `{"oneOf":[{"type":"string"},{"type":"integer"}]}`,
			body: `"hello"`, wantValid: true,
		},
		{
			name: "oneOf fails when multiple match",
			schemaJSON: `{"oneOf":[{"type":"string","enum":["a","b"]},{"type":"string","enum":["b","c"]}]}`,
			body: `"b"`, wantValid: false, errorContains: []string{"oneOf"},
		},
		{
			name: "not passes when value does not match",
			schemaJSON: `{"not":{"type":"string"}}`,
			body: `42`, wantValid: true,
		},
		{
			name: "not fails when value matches",
			schemaJSON: `{"not":{"type":"string"}}`,
			body: `"hello"`, wantValid: false, errorContains: []string{"not"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			schema := compileTestSchema(t, tc.schemaJSON)
			validateOne(t, schema, tc)
		})
	}
}

// 4.8 Conditional keywords
func TestSchemaValidation_ConditionalKeywords(t *testing.T) {
	tests := []validationTest{
		{
			name: "if-then applies when condition matches",
			schemaJSON: `{
				"if": {"properties":{"payment_type":{"const":"credit_card"}},"required":["payment_type"]},
				"then": {"required":["card_number"]}
			}`,
			body: `{"payment_type":"credit_card"}`, wantValid: false, errorContains: []string{"card_number"},
		},
		{
			name: "if-then passes when condition matches and then valid",
			schemaJSON: `{
				"if": {"properties":{"payment_type":{"const":"credit_card"}},"required":["payment_type"]},
				"then": {"required":["card_number"]}
			}`,
			body: `{"payment_type":"credit_card","card_number":"4111"}`, wantValid: true,
		},
		{
			name: "if-else applies when condition does not match",
			schemaJSON: `{
				"if": {"properties":{"payment_type":{"const":"credit_card"}},"required":["payment_type"]},
				"else": {"not":{"required":["card_number"]}}
			}`,
			body: `{"payment_type":"cash","card_number":"4111"}`, wantValid: false, errorContains: []string{"not"},
		},
		{
			name: "if-else passes when else is satisfied",
			schemaJSON: `{
				"if": {"properties":{"payment_type":{"const":"credit_card"}},"required":["payment_type"]},
				"else": {"not":{"required":["card_number"]}}
			}`,
			body: `{"payment_type":"cash"}`, wantValid: true,
		},
		{
			name: "if alone does not constrain when condition true",
			schemaJSON: `{"if":{"type":"string"}}`,
			body: `"hello"`, wantValid: true,
		},
		{
			name: "if alone does not constrain when condition false",
			schemaJSON: `{"if":{"type":"string"}}`,
			body: `42`, wantValid: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			schema := compileTestSchema(t, tc.schemaJSON)
			validateOne(t, schema, tc)
		})
	}
}

// 4.9 Reference keywords via HTTP compilation
func TestSchemaValidation_ReferenceKeywords(t *testing.T) {
	schemaWithRef := `{
		"$schema":"https://json-schema.org/draft/2020-12/schema",
		"$defs":{
			"address":{"type":"object","required":["street","city"],"properties":{"street":{"type":"string"},"city":{"type":"string"},"zip":{"type":"string"}}}
		},
		"type":"object",
		"properties":{
			"address":{"$ref":"#/$defs/address"}
		},
		"required":["address"]
	}`

	t.Run("$ref to $defs validates nested object", func(t *testing.T) {
		schema := compileSchemaViaHTTP(t, schemaWithRef)
		req := &mockRequestWrapper{
			params: map[string]string{},
			body:   io.NopCloser(strings.NewReader(`{"address":{"street":"123 Main"}}`)),
		}
		_, err := validateBody(req, schema)
		if err == nil {
			t.Fatal("expected validation error for missing city")
		}
		errMsg := err.Error()
		if !strings.Contains(errMsg, "/address") {
			t.Errorf("error should contain /address path: %s", errMsg)
		}
		if !strings.Contains(errMsg, "validation failed") {
			t.Errorf("error should mention validation: %s", errMsg)
		}
	})

	refPathSchema := `{
		"$schema":"https://json-schema.org/draft/2020-12/schema",
		"$defs":{
			"address":{"type":"object","required":["street","city","zip"],"properties":{"street":{"type":"string"},"city":{"type":"string"},"zip":{"type":"string"}}}
		},
		"type":"object",
		"properties":{
			"shipping":{"$ref":"#/$defs/address"},
			"billing":{"$ref":"#/$defs/address"}
		},
		"required":["shipping","billing"]
	}`

	t.Run("$ref validates correct instance path", func(t *testing.T) {
		schema := compileSchemaViaHTTP(t, refPathSchema)
		req := &mockRequestWrapper{
			params: map[string]string{},
			body: io.NopCloser(strings.NewReader(`{
				"shipping":{"street":"1 St","city":"NY","zip":"10001"},
				"billing":{"street":"2 St","city":"LA","zip":123}
			}`)),
		}
		_, err := validateBody(req, schema)
		if err == nil {
			t.Fatal("expected validation error")
		}
		errMsg := err.Error()
		if !strings.Contains(errMsg, "/billing/zip") {
			t.Errorf("error should contain /billing/zip path: %s", errMsg)
		}
	})

	t.Run("$ref accepts valid nested objects", func(t *testing.T) {
		schema := compileSchemaViaHTTP(t, refPathSchema)
		req := &mockRequestWrapper{
			params: map[string]string{},
			body: io.NopCloser(strings.NewReader(`{
				"shipping":{"street":"1 St","city":"NY","zip":"10001"},
				"billing":{"street":"2 St","city":"LA","zip":"90001"}
			}`)),
		}
		_, err := validateBody(req, schema)
		if err != nil {
			t.Fatalf("expected valid, got: %v", err)
		}
	})
}

// 4.10 Format keywords
func TestSchemaValidation_FormatKeywords(t *testing.T) {
	tests := []validationTest{
		{
			name: "email accepts valid",
			schemaJSON: `{"properties":{"e":{"type":"string","format":"email"}}}`,
			body: `{"e":"user@example.com"}`, wantValid: true,
		},
		{
			name: "email rejects invalid",
			schemaJSON: `{"properties":{"e":{"type":"string","format":"email"}}}`,
			body: `{"e":"no-at-sign"}`, wantValid: false, errorContains: []string{"/e", "is not valid"},
		},
		{
			name: "date-time accepts valid",
			schemaJSON: `{"properties":{"ts":{"type":"string","format":"date-time"}}}`,
			body: `{"ts":"2024-01-15T10:30:00Z"}`, wantValid: true,
		},
		{
			name: "date-time rejects invalid",
			schemaJSON: `{"properties":{"ts":{"type":"string","format":"date-time"}}}`,
			body: `{"ts":"not-a-date"}`, wantValid: false, errorContains: []string{"/ts", "is not valid"},
		},
		{
			name: "uri accepts valid",
			schemaJSON: `{"properties":{"u":{"type":"string","format":"uri"}}}`,
			body: `{"u":"https://example.com/path"}`, wantValid: true,
		},
		{
			name: "uri rejects invalid",
			schemaJSON: `{"properties":{"u":{"type":"string","format":"uri"}}}`,
			body: `{"u":"not a uri"}`, wantValid: false, errorContains: []string{"/u", "is not valid"},
		},
		{
			name: "ipv4 accepts valid",
			schemaJSON: `{"properties":{"ip":{"type":"string","format":"ipv4"}}}`,
			body: `{"ip":"192.168.1.1"}`, wantValid: true,
		},
		{
			name: "ipv4 rejects invalid",
			schemaJSON: `{"properties":{"ip":{"type":"string","format":"ipv4"}}}`,
			body: `{"ip":"999.999.999.999"}`, wantValid: false, errorContains: []string{"/ip", "is not valid"},
		},
		{
			name: "ipv6 accepts valid",
			schemaJSON: `{"properties":{"ip":{"type":"string","format":"ipv6"}}}`,
			body: `{"ip":"::1"}`, wantValid: true,
		},
		{
			name: "ipv6 rejects invalid",
			schemaJSON: `{"properties":{"ip":{"type":"string","format":"ipv6"}}}`,
			body: `{"ip":"not-an-ipv6"}`, wantValid: false, errorContains: []string{"/ip", "is not valid"},
		},
		{
			name: "uuid accepts valid",
			schemaJSON: `{"properties":{"id":{"type":"string","format":"uuid"}}}`,
			body: `{"id":"550e8400-e29b-41d4-a716-446655440000"}`, wantValid: true,
		},
		{
			name: "uuid rejects invalid",
			schemaJSON: `{"properties":{"id":{"type":"string","format":"uuid"}}}`,
			body: `{"id":"not-a-uuid"}`, wantValid: false, errorContains: []string{"/id", "is not valid"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			schema := compileTestSchema(t, tc.schemaJSON)
			validateOne(t, schema, tc)
		})
	}
}

// 4.11 Boolean schemas
func TestSchemaValidation_BooleanSchemas(t *testing.T) {
	t.Run("true schema accepts any value", func(t *testing.T) {
		runValidationTests(t, `true`, []validationTest{
			{name: "object", body: `{"anything":"goes"}`, wantValid: true},
			{name: "string", body: `"hello"`, wantValid: true},
			{name: "number", body: `42`, wantValid: true},
			{name: "null", body: `null`, wantValid: true},
			{name: "array", body: `[1,2]`, wantValid: true},
		})
	})

	t.Run("false schema rejects any value", func(t *testing.T) {
		var doc interface{}
		json.Unmarshal([]byte("false"), &doc)
		c := jsonschema.NewCompiler()
		c.AssertFormat()
		c.AddResource("test://false.json", doc)
		schema, err := c.Compile("test://false.json")
		if err != nil {
			t.Fatalf("compiling false schema: %v", err)
		}

		for _, body := range []string{`{"anything":"goes"}`, `"hello"`, `42`, `null`, `[1,2]`} {
			req := &mockRequestWrapper{
				params: map[string]string{},
				body:   io.NopCloser(strings.NewReader(body)),
			}
			_, err := validateBody(req, schema)
			if err == nil {
				t.Errorf("false schema should reject %s", body)
			}
		}
	})
}

// 4.12 Edge cases
func TestSchemaValidation_EdgeCases(t *testing.T) {
	tests := []validationTest{
		{
			name: "null value rejected by object type",
			schemaJSON: `{"type":"object"}`,
			body: `null`, wantValid: false, errorContains: []string{"got null"},
		},
		{
			name: "deeply nested path reported correctly",
			schemaJSON: `{"properties":{"a":{"properties":{"b":{"properties":{"c":{"properties":{"d":{"type":"string"}}}}}}}}}`,
			body: `{"a":{"b":{"c":{"d":123}}}}`, wantValid: false,
			errorContains: []string{"/a/b/c/d"},
		},
		{
			name: "type array with multiple types accepts matching",
			schemaJSON: `{"properties":{"v":{"type":["string","number","null"]}}}`,
			body: `{"v":"hello"}`, wantValid: true,
		},
		{
			name: "type array with multiple types rejects non-matching",
			schemaJSON: `{"properties":{"v":{"type":["string","number","null"]}}}`,
			body: `{"v":true}`, wantValid: false, errorContains: []string{"/v", "got boolean"},
		},
		{
			name: "empty object accepted by minProperties 0",
			schemaJSON: `{"type":"object","minProperties":0}`,
			body: `{}`, wantValid: true,
		},
		{
			name: "empty array accepted by minItems 0",
			schemaJSON: `{"type":"array","minItems":0}`,
			body: `[]`, wantValid: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			schema := compileTestSchema(t, tc.schemaJSON)
			validateOne(t, schema, tc)
		})
	}
}

// --- Error formatting tests ---

func validateAndGetError(t *testing.T, schemaJSON string, body string) string {
	t.Helper()
	schema := compileTestSchema(t, schemaJSON)
	req := &mockRequestWrapper{
		params: map[string]string{},
		body:   io.NopCloser(strings.NewReader(body)),
	}
	_, err := validateBody(req, schema)
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
	return err.Error()
}

func validateViaHTTPAndGetError(t *testing.T, schemaJSON string, body string) string {
	t.Helper()
	schema := compileSchemaViaHTTP(t, schemaJSON)
	req := &mockRequestWrapper{
		params: map[string]string{},
		body:   io.NopCloser(strings.NewReader(body)),
	}
	_, err := validateBody(req, schema)
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
	return err.Error()
}

// 5.1
func TestErrorFormatting_SingleFieldError(t *testing.T) {
	errMsg := validateAndGetError(t,
		`{"properties":{"name":{"type":"string"}},"required":["name"]}`,
		`{"name":123}`,
	)
	if !strings.HasPrefix(errMsg, "[dynamic-json-schema-validator] validation failed") {
		t.Errorf("error should have prefix: %s", errMsg)
	}
	if !strings.Contains(errMsg, "/name") {
		t.Errorf("error should contain /name path: %s", errMsg)
	}
	if !strings.Contains(errMsg, "got number") {
		t.Errorf("error should mention type mismatch: %s", errMsg)
	}
}

// 5.2
func TestErrorFormatting_MultipleFieldErrors(t *testing.T) {
	errMsg := validateAndGetError(t,
		`{"properties":{"a":{"type":"string"},"b":{"type":"integer"}},"required":["a","b"]}`,
		`{"a":123,"b":"not-int"}`,
	)
	if !strings.Contains(errMsg, ";") {
		t.Errorf("multiple errors should be separated by ';': %s", errMsg)
	}
	if !strings.Contains(errMsg, "/a") {
		t.Errorf("should contain /a path: %s", errMsg)
	}
	if !strings.Contains(errMsg, "/b") {
		t.Errorf("should contain /b path: %s", errMsg)
	}
}

// 5.3
func TestErrorFormatting_NestedObjectError(t *testing.T) {
	errMsg := validateAndGetError(t,
		`{"properties":{"user":{"properties":{"email":{"type":"string","format":"email"}},"required":["email"]}}}`,
		`{"user":{"email":"not-email"}}`,
	)
	if !strings.Contains(errMsg, "/user/email") {
		t.Errorf("error should contain /user/email path: %s", errMsg)
	}
}

// 5.4
func TestErrorFormatting_ArrayItemError(t *testing.T) {
	errMsg := validateAndGetError(t,
		`{"type":"array","prefixItems":[{"type":"string"},{"type":"integer"}]}`,
		`["hello","not-int"]`,
	)
	if !strings.Contains(errMsg, "/1") {
		t.Errorf("error should contain /1 index path: %s", errMsg)
	}
}

// 5.5
func TestErrorFormatting_CompositionErrors(t *testing.T) {
	errMsg := validateAndGetError(t,
		`{"allOf":[{"required":["a"]},{"required":["b"]}]}`,
		`{}`,
	)
	if !strings.Contains(errMsg, "allOf") {
		t.Errorf("error should mention allOf: %s", errMsg)
	}
	if !strings.Contains(errMsg, "missing property") {
		t.Errorf("error should mention missing property: %s", errMsg)
	}
}

// 5.6
func TestErrorFormatting_RefChainError(t *testing.T) {
	schemaJSON := `{
		"$schema":"https://json-schema.org/draft/2020-12/schema",
		"$defs":{
			"address":{"type":"object","required":["street","city","zip"],"properties":{"street":{"type":"string"},"city":{"type":"string"},"zip":{"type":"string"}}}
		},
		"type":"object",
		"properties":{
			"billing":{"$ref":"#/$defs/address"}
		},
		"required":["billing"]
	}`
	errMsg := validateViaHTTPAndGetError(t, schemaJSON,
		`{"billing":{"street":"1 St","city":"LA","zip":123}}`,
	)
	if !strings.Contains(errMsg, "/billing/zip") {
		t.Errorf("error should contain /billing/zip path: %s", errMsg)
	}
}

// 5.7
func TestErrorFormatting_DeeplyNestedPath(t *testing.T) {
	errMsg := validateAndGetError(t,
		`{"properties":{"a":{"properties":{"b":{"properties":{"c":{"properties":{"d":{"type":"string"}}}}}}}}}`,
		`{"a":{"b":{"c":{"d":123}}}}`,
	)
	if !strings.Contains(errMsg, "/a/b/c/d") {
		t.Errorf("error should contain /a/b/c/d path: %s", errMsg)
	}
}

// 5.8
func TestErrorFormatting_PrefixConsistency(t *testing.T) {
	prefix := "[dynamic-json-schema-validator] validation failed"

	cases := []struct {
		name       string
		schemaJSON string
		body       string
	}{
		{"type error", `{"properties":{"v":{"type":"string"}}}`, `{"v":123}`},
		{"required error", `{"required":["a"]}`, `{}`},
		{"enum error", `{"properties":{"v":{"enum":["a","b"]}}}`, `{"v":"c"}`},
		{"pattern error", `{"properties":{"v":{"type":"string","pattern":"^\\d+$"}}}`, `{"v":"abc"}`},
		{"composition error", `{"allOf":[{"required":["x"]}]}`, `{}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errMsg := validateAndGetError(t, tc.schemaJSON, tc.body)
			if !strings.HasPrefix(errMsg, prefix) {
				t.Errorf("error should start with prefix:\ngot:  %s\nwant prefix: %s", errMsg, prefix)
			}
		})
	}
}
