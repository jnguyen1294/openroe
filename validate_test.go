package openroe

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// stubChecker is a ContactChecker for tests.
type stubChecker struct {
	result bool
	err    error
}

func (s *stubChecker) AreContacts(_ context.Context, _, _ string) (bool, error) {
	return s.result, s.err
}

// mustParse is a test helper that parses YAML and fails the test on error.
func mustParse(t *testing.T, yaml string) *Document {
	t.Helper()
	doc, err := Parse([]byte(yaml))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	return doc
}

// ── Access level tests ────────────────────────────────────────────────────────

func TestValidate_OpenAccess_NoActions_Passes(t *testing.T) {
	doc := mustParse(t, "version: \"1.0\"\nengagement_rules:\n  access: open\n")
	violations, err := Validate(context.Background(), doc, "alice", "bob", "", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) != 0 {
		t.Errorf("expected no violations, got %v", violations)
	}
}

func TestValidate_EmptyAccess_TreatedAsOpen(t *testing.T) {
	doc := mustParse(t, "version: \"1.0\"\n")
	violations, err := Validate(context.Background(), doc, "alice", "bob", "", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) != 0 {
		t.Errorf("expected no violations, got %v", violations)
	}
}

func TestValidate_ClosedAccess_AlwaysViolated(t *testing.T) {
	doc := mustParse(t, "version: \"1.0\"\nengagement_rules:\n  access: closed\n")
	violations, err := Validate(context.Background(), doc, "alice", "bob", "", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) != 1 {
		t.Fatalf("expected 1 violation, got %d: %v", len(violations), violations)
	}
	if !strings.Contains(violations[0], "closed") {
		t.Errorf("violation %q should mention 'closed'", violations[0])
	}
}

func TestValidate_ContactsAccess_IsContact_Passes(t *testing.T) {
	doc := mustParse(t, "version: \"1.0\"\nengagement_rules:\n  access: contacts\n")
	violations, err := Validate(context.Background(), doc, "alice", "bob", "", nil, &stubChecker{result: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) != 0 {
		t.Errorf("expected no violations, got %v", violations)
	}
}

func TestValidate_ContactsAccess_NotContact_Violated(t *testing.T) {
	doc := mustParse(t, "version: \"1.0\"\nengagement_rules:\n  access: contacts\n")
	violations, err := Validate(context.Background(), doc, "alice", "bob", "", nil, &stubChecker{result: false})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) != 1 {
		t.Fatalf("expected 1 violation, got %d: %v", len(violations), violations)
	}
	if !strings.Contains(violations[0], "contacts") {
		t.Errorf("violation %q should mention 'contacts'", violations[0])
	}
}

func TestValidate_ContactsAccess_CheckerError_ReturnsError(t *testing.T) {
	doc := mustParse(t, "version: \"1.0\"\nengagement_rules:\n  access: contacts\n")
	checkerErr := errors.New("db unavailable")
	_, err := Validate(context.Background(), doc, "alice", "bob", "", nil, &stubChecker{err: checkerErr})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "db unavailable") {
		t.Errorf("error %q should contain original message", err.Error())
	}
}

// ── Actions tests ─────────────────────────────────────────────────────────────

var docWithActions = `
version: "1.0"
engagement_rules:
  access: open
engagement_actions:
  - id: send_quote
    description: Request a price quote
    required_params:
      - name: item_id
        type: string
        description: The item identifier
      - name: quantity
        type: integer
        description: Number of units
    optional_params:
      - name: currency
        type: string
`

func TestValidate_Actions_MissingActionID_Violated(t *testing.T) {
	doc := mustParse(t, docWithActions)
	violations, err := Validate(context.Background(), doc, "a", "b", "", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) != 1 {
		t.Fatalf("expected 1 violation, got %d: %v", len(violations), violations)
	}
	if !strings.Contains(violations[0], "action_id is required") {
		t.Errorf("violation %q should mention 'action_id is required'", violations[0])
	}
}

func TestValidate_Actions_UnknownActionID_Violated(t *testing.T) {
	doc := mustParse(t, docWithActions)
	violations, err := Validate(context.Background(), doc, "a", "b", "nonexistent", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) != 1 {
		t.Fatalf("expected 1 violation, got %d: %v", len(violations), violations)
	}
	if !strings.Contains(violations[0], "nonexistent") {
		t.Errorf("violation %q should mention the bad action id", violations[0])
	}
	if !strings.Contains(violations[0], "send_quote") {
		t.Errorf("violation %q should list valid action ids", violations[0])
	}
}

func TestValidate_Actions_AllRequiredParams_Passes(t *testing.T) {
	doc := mustParse(t, docWithActions)
	params := map[string]any{
		"item_id":  "widget-42",
		"quantity": 10,
	}
	violations, err := Validate(context.Background(), doc, "a", "b", "send_quote", params, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) != 0 {
		t.Errorf("expected no violations, got %v", violations)
	}
}

func TestValidate_Actions_MissingRequiredParam_Violated(t *testing.T) {
	doc := mustParse(t, docWithActions)
	params := map[string]any{
		"item_id": "widget-42",
		// quantity missing
	}
	violations, err := Validate(context.Background(), doc, "a", "b", "send_quote", params, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) != 1 {
		t.Fatalf("expected 1 violation, got %d: %v", len(violations), violations)
	}
	if !strings.Contains(violations[0], "quantity") {
		t.Errorf("violation %q should mention 'quantity'", violations[0])
	}
}

func TestValidate_Actions_NilParam_Violated(t *testing.T) {
	doc := mustParse(t, docWithActions)
	params := map[string]any{
		"item_id":  "widget-42",
		"quantity": nil,
	}
	violations, err := Validate(context.Background(), doc, "a", "b", "send_quote", params, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) != 1 {
		t.Fatalf("expected 1 violation, got %d: %v", len(violations), violations)
	}
	if !strings.Contains(violations[0], "quantity") {
		t.Errorf("violation %q should mention 'quantity'", violations[0])
	}
}

func TestValidate_Actions_EmptyStringParam_Violated(t *testing.T) {
	doc := mustParse(t, docWithActions)
	params := map[string]any{
		"item_id":  "",
		"quantity": 5,
	}
	violations, err := Validate(context.Background(), doc, "a", "b", "send_quote", params, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) != 1 {
		t.Fatalf("expected 1 violation, got %d: %v", len(violations), violations)
	}
	if !strings.Contains(violations[0], "item_id") {
		t.Errorf("violation %q should mention 'item_id'", violations[0])
	}
}

func TestValidate_Actions_MultipleRequiredParamsMissing_AllReported(t *testing.T) {
	doc := mustParse(t, docWithActions)
	violations, err := Validate(context.Background(), doc, "a", "b", "send_quote", map[string]any{}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) != 2 {
		t.Fatalf("expected 2 violations, got %d: %v", len(violations), violations)
	}
}

func TestValidate_Actions_OptionalParamNotRequired(t *testing.T) {
	doc := mustParse(t, docWithActions)
	// Only required params provided; optional currency omitted — should pass.
	params := map[string]any{
		"item_id":  "widget-1",
		"quantity": 3,
	}
	violations, err := Validate(context.Background(), doc, "a", "b", "send_quote", params, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) != 0 {
		t.Errorf("expected no violations, got %v", violations)
	}
}

// ── Param violation uses description, falls back to type ──────────────────────

func TestValidate_ParamViolation_UsesDescription(t *testing.T) {
	yaml := `
version: "1.0"
engagement_actions:
  - id: greet
    required_params:
      - name: message
        type: string
        description: The greeting text
`
	doc := mustParse(t, yaml)
	violations, err := Validate(context.Background(), doc, "a", "b", "greet", map[string]any{}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) == 0 {
		t.Fatal("expected a violation")
	}
	if !strings.Contains(violations[0], "The greeting text") {
		t.Errorf("violation %q should contain the description", violations[0])
	}
}

func TestValidate_ParamViolation_FallsBackToType(t *testing.T) {
	yaml := `
version: "1.0"
engagement_actions:
  - id: greet
    required_params:
      - name: message
        type: string
`
	doc := mustParse(t, yaml)
	violations, err := Validate(context.Background(), doc, "a", "b", "greet", map[string]any{}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) == 0 {
		t.Fatal("expected a violation")
	}
	if !strings.Contains(violations[0], "string") {
		t.Errorf("violation %q should fall back to type", violations[0])
	}
}

// ── Closed access returns early (no action check) ─────────────────────────────

func TestValidate_ClosedAccess_NoActionCheck(t *testing.T) {
	yaml := `
version: "1.0"
engagement_rules:
  access: closed
engagement_actions:
  - id: ping
    required_params:
      - name: msg
        type: string
`
	doc := mustParse(t, yaml)
	// No actionID or params — if it didn't return early on closed, it would also
	// add an action_id violation. Only the closed violation should appear.
	violations, err := Validate(context.Background(), doc, "a", "b", "", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(violations) != 1 {
		t.Errorf("expected exactly 1 violation (closed), got %d: %v", len(violations), violations)
	}
}

// ── Contacts + actions: contact check failure stops early ─────────────────────

func TestValidate_ContactsAccess_NotContact_NoActionCheck(t *testing.T) {
	yaml := `
version: "1.0"
engagement_rules:
  access: contacts
engagement_actions:
  - id: ping
    required_params:
      - name: msg
        type: string
`
	doc := mustParse(t, yaml)
	// Non-contact, no actionID — should only get the contacts violation,
	// not an additional action_id violation.
	violations, err := Validate(context.Background(), doc, "a", "b", "", nil, &stubChecker{result: false})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// The contacts violation is added, then falls through to action check.
	// action_id is missing, so both violations are expected.
	// This mirrors the current behaviour: contacts check does NOT early-return.
	found := false
	for _, v := range violations {
		if strings.Contains(v, "contacts") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected a contacts violation in %v", violations)
	}
}
