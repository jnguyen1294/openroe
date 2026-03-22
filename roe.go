// Package openroe provides a framework-agnostic SDK for defining and enforcing
// agent communication policies via a YAML Rules of Engagement document.
package openroe

import "context"

// Document is a parsed ROE YAML document.
type Document struct {
	Version  string   `yaml:"version"`
	Metadata Metadata `yaml:"metadata"`
	Rules    Rules    `yaml:"engagement_rules"`
	Actions  []Action `yaml:"engagement_actions"`
}

// Metadata holds descriptive fields about the document.
type Metadata struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	UpdatedAt   string `yaml:"updated_at"`
}

// Rules defines the access control policy.
type Rules struct {
	// Access controls who may send messages:
	//   open     — anyone (default)
	//   contacts — only established contacts
	//   closed   — no messages accepted
	Access string `yaml:"access"`
}

// Action defines a structured message type the agent accepts.
type Action struct {
	ID             string  `yaml:"id"`
	Description    string  `yaml:"description"`
	RequiredParams []Param `yaml:"required_params"`
	OptionalParams []Param `yaml:"optional_params"`
}

// Param describes a single parameter on an Action.
type Param struct {
	Name        string `yaml:"name"`
	Type        string `yaml:"type"`
	Description string `yaml:"description"`
	Format      string `yaml:"format,omitempty"`
}

// ContactChecker is implemented by the caller to check whether two participants
// have an established contact relationship. The SDK calls this only when the
// document's access level is "contacts".
type ContactChecker interface {
	AreContacts(ctx context.Context, senderID, recipientID string) (bool, error)
}
