package openroe

import (
	"errors"
	"fmt"

	"gopkg.in/yaml.v3"
)

// Parse parses and validates a ROE YAML document.
// Returns an error if the YAML is malformed or fails schema validation.
func Parse(data []byte) (*Document, error) {
	var doc Document
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("invalid YAML: %w", err)
	}
	if err := validateDocument(&doc); err != nil {
		return nil, err
	}
	return &doc, nil
}

func validateDocument(doc *Document) error {
	if doc.Version == "" {
		return errors.New("field 'version' is required")
	}

	access := doc.Rules.Access
	if access == "" {
		access = "open"
	}
	switch access {
	case "open", "contacts", "closed":
	default:
		return errors.New("engagement_rules.access must be one of: open, contacts, closed")
	}

	seen := map[string]bool{}
	for _, action := range doc.Actions {
		if action.ID == "" {
			return errors.New("each engagement_action must have a non-empty 'id'")
		}
		if seen[action.ID] {
			return fmt.Errorf("duplicate engagement_action id: %s", action.ID)
		}
		seen[action.ID] = true

		for _, p := range action.RequiredParams {
			if p.Name == "" {
				return fmt.Errorf("each required_param in action '%s' must have a non-empty 'name'", action.ID)
			}
		}
	}

	return nil
}
