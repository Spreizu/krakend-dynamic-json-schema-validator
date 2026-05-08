package main

import (
	"testing"
)

func TestResolveTemplate_SingleParam(t *testing.T) {
	result, err := resolveTemplate("/forms/{id}/schema", map[string]string{"Id": "42"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "/forms/42/schema" {
		t.Errorf("got %q, want /forms/42/schema", result)
	}
}

func TestResolveTemplate_MultipleParams(t *testing.T) {
	result, err := resolveTemplate("/orgs/{org}/forms/{id}/schema", map[string]string{"Org": "acme", "Id": "7"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "/orgs/acme/forms/7/schema" {
		t.Errorf("got %q, want /orgs/acme/forms/7/schema", result)
	}
}

func TestResolveTemplate_TitleCasedParam(t *testing.T) {
	result, err := resolveTemplate("/forms/{FormId}/schema", map[string]string{"FormId": "42"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "/forms/42/schema" {
		t.Errorf("got %q, want /forms/42/schema", result)
	}
}

func TestResolveTemplate_LowercaseTemplateTitleCasedParam(t *testing.T) {
	result, err := resolveTemplate("/orgs/{org}/forms/{form_id}/schema", map[string]string{"Org": "acme", "Form_id": "99"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "/orgs/acme/forms/99/schema" {
		t.Errorf("got %q, want /orgs/acme/forms/99/schema", result)
	}
}

func TestResolveTemplate_MissingParam(t *testing.T) {
	_, err := resolveTemplate("/forms/{id}/schema", map[string]string{})
	if err == nil {
		t.Fatal("expected error for missing param, got nil")
	}
}

func TestResolveTemplate_NoPlaceholders(t *testing.T) {
	result, err := resolveTemplate("/static/schema", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "/static/schema" {
		t.Errorf("got %q, want /static/schema", result)
	}
}
