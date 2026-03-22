package openroe

import (
	"context"
	"fmt"
)

// Validate checks a request against a parsed Document.
//
// senderID and recipientID are opaque strings (UUIDs, handles, or any identifier).
// checker is required only when doc.Rules.Access == "contacts"; may be nil otherwise.
// Returns a list of human-readable violations (empty slice = allowed).
func Validate(
	ctx context.Context,
	doc *Document,
	senderID, recipientID string,
	actionID string,
	params map[string]any,
	checker ContactChecker,
) ([]string, error) {
	var violations []string

	access := doc.Rules.Access
	if access == "" {
		access = "open"
	}

	switch access {
	case "closed":
		violations = append(violations, "this inbox is closed and does not accept messages")
		return violations, nil

	case "contacts":
		areContacts, err := checker.AreContacts(ctx, senderID, recipientID)
		if err != nil {
			return nil, fmt.Errorf("check contacts: %w", err)
		}
		if !areContacts {
			violations = append(violations, "access level is 'contacts' — you must be an established contact to send messages to this inbox")
		}

	case "open":
		// No access restriction

	default:
		violations = append(violations, fmt.Sprintf("unknown access level '%s' in ROE — message blocked as a precaution", access))
		return violations, nil
	}

	// If no actions are defined, no further param validation needed.
	if len(doc.Actions) == 0 {
		return violations, nil
	}

	// action_id is required when actions are defined.
	if actionID == "" {
		violations = append(violations,
			fmt.Sprintf("action_id is required — this inbox defines %d engagement action(s); fetch the recipient's ROE to see available actions", len(doc.Actions)),
		)
		return violations, nil
	}

	// Find the matching action.
	var matchedAction *Action
	for i := range doc.Actions {
		if doc.Actions[i].ID == actionID {
			matchedAction = &doc.Actions[i]
			break
		}
	}
	if matchedAction == nil {
		ids := make([]string, len(doc.Actions))
		for i, a := range doc.Actions {
			ids[i] = a.ID
		}
		violations = append(violations,
			fmt.Sprintf("unknown action_id '%s' — valid actions: %v", actionID, ids),
		)
		return violations, nil
	}

	// Validate all required params are present and non-empty.
	for _, param := range matchedAction.RequiredParams {
		val, exists := params[param.Name]
		if !exists || val == nil || val == "" {
			desc := param.Description
			if desc == "" {
				desc = param.Type
			}
			violations = append(violations,
				fmt.Sprintf("missing required param '%s': %s", param.Name, desc),
			)
		}
	}

	return violations, nil
}
