## ADDED Requirements

### Requirement: Type keyword validation
The plugin SHALL validate all JSON Schema type keywords (`string`, `number`, `integer`, `boolean`, `array`, `object`, `null`) and type arrays (e.g., `["string", "null"]`) through the `validateBody` pipeline, rejecting mismatched types and producing errors containing the instance path and type mismatch description.

#### Scenario: String type accepts string, rejects number
- **WHEN** the schema defines `{"properties":{"name":{"type":"string"}}}` and the request body is `{"name":123}`
- **THEN** validation SHALL fail with an error containing `"/name"` and `"got number"`

#### Scenario: Type array accepts any matching type
- **WHEN** the schema defines `{"type":["string","null"]}` and the request body is `"hello"`
- **THEN** validation SHALL pass

#### Scenario: Integer type rejects float
- **WHEN** the schema defines `{"properties":{"count":{"type":"integer"}}}` and the request body is `{"count":1.5}`
- **THEN** validation SHALL fail with an error containing `"got number"`

### Requirement: Enum and const keyword validation
The plugin SHALL validate `enum` and `const` keywords, including null values and complex object constants.

#### Scenario: Enum rejects value not in list
- **WHEN** the schema defines `{"properties":{"color":{"enum":["red","green","blue"]}}}` and the request body is `{"color":"purple"}`
- **THEN** validation SHALL fail with an error containing `"value must be one of"`

#### Scenario: Const rejects mismatched value
- **WHEN** the schema defines `{"properties":{"version":{"const":2}}}` and the request body is `{"version":3}`
- **THEN** validation SHALL fail with an error containing `"value must"`

#### Scenario: Enum accepts null
- **WHEN** the schema defines `{"enum":["a",null]}` and the request body is `null`
- **THEN** validation SHALL pass

### Requirement: Numeric keyword validation
The plugin SHALL validate `multipleOf`, `minimum`, `maximum`, `exclusiveMinimum`, and `exclusiveMaximum` keywords.

#### Scenario: multipleOf rejects non-multiple
- **WHEN** the schema defines `{"properties":{"qty":{"type":"integer","multipleOf":5}}}` and the request body is `{"qty":13}`
- **THEN** validation SHALL fail with an error containing `"multipleOf"`

#### Scenario: exclusiveMinimum rejects boundary value
- **WHEN** the schema defines `{"properties":{"age":{"type":"integer","exclusiveMinimum":0}}}` and the request body is `{"age":0}`
- **THEN** validation SHALL fail with an error containing `"exclusiveMinimum"`

#### Scenario: maximum rejects value above limit
- **WHEN** the schema defines `{"properties":{"score":{"type":"number","maximum":100}}}` and the request body is `{"score":101}`
- **THEN** validation SHALL fail with an error containing `"maximum"`

### Requirement: String keyword validation
The plugin SHALL validate `minLength`, `maxLength`, and `pattern` keywords.

#### Scenario: minLength rejects short string
- **WHEN** the schema defines `{"properties":{"name":{"type":"string","minLength":2}}}` and the request body is `{"name":"A"}`
- **THEN** validation SHALL fail with an error containing `"minLength"`

#### Scenario: pattern rejects non-matching string
- **WHEN** the schema defines `{"properties":{"code":{"type":"string","pattern":"^[A-Z]{3}-\\d{4}$"}}}` and the request body is `{"code":"abc-1234"}`
- **THEN** validation SHALL fail with an error containing `"does not match pattern"`

### Requirement: Array keyword validation
The plugin SHALL validate `prefixItems`, `items`, `minItems`, `maxItems`, `uniqueItems`, `contains`, `minContains`, and `maxContains` keywords per Draft 2020-12 semantics.

#### Scenario: prefixItems type mismatch at index
- **WHEN** the schema defines `{"type":"array","prefixItems":[{"type":"string"},{"type":"integer"}]}` and the request body is `["hello","world"]`
- **THEN** validation SHALL fail with an error containing `"/1"` and `"got string"`

#### Scenario: items false rejects additional items
- **WHEN** the schema defines `{"type":"array","prefixItems":[{"type":"string"}],"items":false}` and the request body is `["hello","extra"]`
- **THEN** validation SHALL fail with an error containing `"additionalItem"` or `"false schema"`

#### Scenario: uniqueItems rejects duplicates
- **WHEN** the schema defines `{"type":"array","uniqueItems":true}` and the request body is `[1,1,2]`
- **THEN** validation SHALL fail with an error containing `"are equal"`

#### Scenario: contains requires at least one match
- **WHEN** the schema defines `{"type":"array","contains":{"type":"integer"},"minContains":1,"maxContains":3}` and the request body is `["a","b"]`
- **THEN** validation SHALL fail with an error containing `"contains"` or `"minContains"`

### Requirement: Object keyword validation
The plugin SHALL validate `properties`, `required`, `additionalProperties`, `patternProperties`, `propertyNames`, `dependentRequired`, `minProperties`, and `maxProperties` keywords.

#### Scenario: dependentRequired triggers when property present
- **WHEN** the schema defines `{"dependentRequired":{"email":["name"]}}` and the request body is `{"email":"a@b.com"}`
- **THEN** validation SHALL fail with an error containing `"required, if"`

#### Scenario: propertyNames rejects invalid name
- **WHEN** the schema defines `{"propertyNames":{"pattern":"^[a-zA-Z]+$"}}` and the request body is `{"123bad":"value"}`
- **THEN** validation SHALL fail with an error containing `"propertyName"`

#### Scenario: patternProperties validates matching keys
- **WHEN** the schema defines `{"patternProperties":{"^x-":{"type":"string"}}}` and the request body is `{"x-custom":123}`
- **THEN** validation SHALL fail with an error containing `"/x-custom"` and `"got number"`

### Requirement: Composition keyword validation
The plugin SHALL validate `allOf`, `anyOf`, `oneOf`, and `not` keywords.

#### Scenario: allOf requires all sub-schemas to match
- **WHEN** the schema defines `{"allOf":[{"required":["a"]},{"required":["b"]}]}` and the request body is `{"a":"ok"}`
- **THEN** validation SHALL fail with an error containing `"'allOf' failed"` and `"missing property"`

#### Scenario: oneOf rejects when multiple subschemas match
- **WHEN** the schema defines `{"oneOf":[{"type":"string","enum":["a","b"]},{"type":"string","enum":["b","c"]}]}` and the request body is `"b"`
- **THEN** validation SHALL fail with an error containing `"'oneOf' failed"` and `"subschemas"`

#### Scenario: not rejects matching value
- **WHEN** the schema defines `{"not":{"type":"string"}}` and the request body is `"hello"`
- **THEN** validation SHALL fail with an error containing `"'not' failed"`

### Requirement: Conditional keyword validation
The plugin SHALL validate `if`/`then`/`else` keywords, applying the correct branch based on the `if` condition.

#### Scenario: if-then applies when condition matches
- **WHEN** the schema defines `if: {properties: {payment_type: {const: "credit_card"}}, required: ["payment_type"]}, then: {required: ["card_number"]}` and the request body is `{"payment_type":"credit_card"}`
- **THEN** validation SHALL fail with an error containing `"card_number"`

#### Scenario: if-else applies when condition does not match
- **WHEN** the schema defines `if: {properties: {payment_type: {const: "credit_card"}}, required: ["payment_type"]}, else: {not: {required: ["card_number"]}}` and the request body is `{"payment_type":"cash","card_number":"4111"}`
- **THEN** validation SHALL fail with an error containing `"'not' failed"`

### Requirement: Reference keyword validation via HTTP compilation
The plugin SHALL validate `$ref` and `$defs` keywords compiled through the production HTTP fetch path (`fetchAndCompileSchema`), ensuring base URI resolution works correctly.

#### Scenario: $ref to $defs validates nested object
- **WHEN** the schema defines `$defs.address` with `required:["street","city"]` and `properties.address` uses `$ref:#/$defs/address` and the request body is `{"address":{"street":"123 Main"}}`
- **THEN** validation SHALL fail with an error containing `"missing property"` and `"city"`

#### Scenario: $ref validates correct instance path
- **WHEN** the schema defines two properties referencing the same `$defs` schema and one is valid and the other invalid
- **THEN** the error SHALL contain the path to the invalid property (e.g., `"/billing/zip"` not `"/shipping/zip"`)

### Requirement: Format keyword validation with assertions enabled
The plugin SHALL validate `format` keywords with format assertions enabled (`compiler.AssertFormat()`), rejecting invalid values for `date-time`, `email`, `uri`, `ipv4`, `ipv6`, and `uuid`.

#### Scenario: Invalid email format rejected
- **WHEN** the schema defines `{"properties":{"email":{"type":"string","format":"email"}}}` and the request body is `{"email":"no-at-sign"}`
- **THEN** validation SHALL fail with an error containing `"/email"` and `"is not valid"`

#### Scenario: Invalid date-time rejected
- **WHEN** the schema defines `{"properties":{"ts":{"type":"string","format":"date-time"}}}` and the request body is `{"ts":"not-a-date"}`
- **THEN** validation SHALL fail with an error containing `"/ts"` and `"is not valid"`

### Requirement: Boolean schema validation
The plugin SHALL validate boolean schemas (`true` accepts everything, `false` rejects everything).

#### Scenario: False schema rejects any value
- **WHEN** the schema is `false` and the request body is `{"anything":"goes"}`
- **THEN** validation SHALL fail with an error containing `"false schema"`

#### Scenario: True schema accepts any value
- **WHEN** the schema is `true` and the request body is `{"anything":"goes"}`
- **THEN** validation SHALL pass

### Requirement: Edge case validation
The plugin SHALL handle null values, deeply nested paths (3+ levels), and type arrays correctly.

#### Scenario: Null value rejected by object type
- **WHEN** the schema defines `{"type":"object"}` and the request body is `null`
- **THEN** validation SHALL fail with an error containing `"got null"`

#### Scenario: Deeply nested path reported correctly
- **WHEN** the schema defines 4 levels of nested object properties and the leaf value has wrong type
- **THEN** the error SHALL contain the full path `/a/b/c/d`
