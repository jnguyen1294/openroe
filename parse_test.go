package openroe

import (
	"strings"
	"testing"
)

func TestParse_Valid(t *testing.T) {
	yaml := []byte(`
version: "1.0"
metadata:
  name: Test ROE
engagement_rules:
  access: open
`)
	doc, err := Parse(yaml)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if doc.Version != "1.0" {
		t.Errorf("version = %q, want %q", doc.Version, "1.0")
	}
	if doc.Rules.Access != "open" {
		t.Errorf("access = %q, want %q", doc.Rules.Access, "open")
	}
}

func TestParse_AllAccessLevels(t *testing.T) {
	for _, access := range []string{"open", "contacts", "closed"} {
		t.Run(access, func(t *testing.T) {
			yaml := []byte("version: \"1.0\"\nengagement_rules:\n  access: " + access + "\n")
			doc, err := Parse(yaml)
			if err != nil {
				t.Fatalf("unexpected error for access=%q: %v", access, err)
			}
			if doc.Rules.Access != access {
				t.Errorf("access = %q, want %q", doc.Rules.Access, access)
			}
		})
	}
}

func TestParse_EmptyAccessDefaultsToOpen(t *testing.T) {
	yaml := []byte("version: \"1.0\"\n")
	doc, err := Parse(yaml)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Empty is valid; Validate will treat it as open
	if doc.Rules.Access != "" {
		t.Errorf("expected empty access, got %q", doc.Rules.Access)
	}
}

func TestParse_MissingVersion(t *testing.T) {
	yaml := []byte("engagement_rules:\n  access: open\n")
	_, err := Parse(yaml)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "version") {
		t.Errorf("error %q should mention 'version'", err.Error())
	}
}

func TestParse_InvalidAccessLevel(t *testing.T) {
	yaml := []byte("version: \"1.0\"\nengagement_rules:\n  access: public\n")
	_, err := Parse(yaml)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "access") {
		t.Errorf("error %q should mention 'access'", err.Error())
	}
}

func TestParse_MalformedYAML(t *testing.T) {
	_, err := Parse([]byte(":\tbad yaml{{"))
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "invalid YAML") {
		t.Errorf("error %q should say 'invalid YAML'", err.Error())
	}
}

func TestParse_Actions_Valid(t *testing.T) {
	yaml := []byte(`
version: "1.0"
engagement_actions:
  - id: send_quote
    description: Send a quote
    required_params:
      - name: item_id
        type: string
      - name: quantity
        type: integer
    optional_params:
      - name: currency
        type: string
`)
	doc, err := Parse(yaml)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(doc.Actions) != 1 {
		t.Fatalf("len(actions) = %d, want 1", len(doc.Actions))
	}
	a := doc.Actions[0]
	if a.ID != "send_quote" {
		t.Errorf("action id = %q, want %q", a.ID, "send_quote")
	}
	if len(a.RequiredParams) != 2 {
		t.Errorf("len(required_params) = %d, want 2", len(a.RequiredParams))
	}
	if len(a.OptionalParams) != 1 {
		t.Errorf("len(optional_params) = %d, want 1", len(a.OptionalParams))
	}
}

func TestParse_Actions_EmptyID(t *testing.T) {
	yaml := []byte(`
version: "1.0"
engagement_actions:
  - id: ""
    description: No ID
`)
	_, err := Parse(yaml)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "id") {
		t.Errorf("error %q should mention 'id'", err.Error())
	}
}

func TestParse_Actions_DuplicateID(t *testing.T) {
	yaml := []byte(`
version: "1.0"
engagement_actions:
  - id: ping
  - id: ping
`)
	_, err := Parse(yaml)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "duplicate") {
		t.Errorf("error %q should mention 'duplicate'", err.Error())
	}
}

func TestParse_Actions_RequiredParamEmptyName(t *testing.T) {
	yaml := []byte(`
version: "1.0"
engagement_actions:
  - id: greet
    required_params:
      - name: ""
        type: string
`)
	_, err := Parse(yaml)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "name") {
		t.Errorf("error %q should mention 'name'", err.Error())
	}
}

func TestParse_MetadataFields(t *testing.T) {
	yaml := []byte(`
version: "2.0"
metadata:
  name: My ROE
  description: Controls access
  updated_at: "2024-06-01"
`)
	doc, err := Parse(yaml)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if doc.Metadata.Name != "My ROE" {
		t.Errorf("metadata.name = %q, want %q", doc.Metadata.Name, "My ROE")
	}
	if doc.Metadata.UpdatedAt != "2024-06-01" {
		t.Errorf("metadata.updated_at = %q, want %q", doc.Metadata.UpdatedAt, "2024-06-01")
	}
}
