package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func validateBody(req RequestWrapper, schema *jsonschema.Schema) (io.ReadCloser, error) {
	body, err := io.ReadAll(req.Body())
	if err != nil {
		return nil, fmt.Errorf("[%s] reading request body: %w", pluginName, err)
	}
	req.Body().Close()

	if len(body) == 0 {
		return nil, fmt.Errorf("[%s] empty request body", pluginName)
	}

	var data interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("[%s] invalid JSON: %w", pluginName, err)
	}

	if err := schema.Validate(data); err != nil {
		return nil, formatValidationError(err)
	}

	return io.NopCloser(bytes.NewReader(body)), nil
}

func formatValidationError(err error) error {
	ve, ok := err.(*jsonschema.ValidationError)
	if !ok {
		return fmt.Errorf("[%s] validation failed: %s", pluginName, err.Error())
	}

	output := ve.BasicOutput()
	var details []string
	collectOutput(output, &details)

	msg := fmt.Sprintf("[%s] validation failed", pluginName)
	if len(details) > 0 {
		msg += ": " + strings.Join(details, "; ")
	}
	return fmt.Errorf("%s", msg)
}

func collectOutput(unit *jsonschema.OutputUnit, details *[]string) {
	if unit.Error != nil {
		loc := unit.InstanceLocation
		if loc == "" {
			loc = "/"
		}
		*details = append(*details, fmt.Sprintf("%s: %s", loc, unit.Error))
	}
	for i := range unit.Errors {
		collectOutput(&unit.Errors[i], details)
	}
}
