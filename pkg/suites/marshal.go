package suites

import (
	"encoding/json"
	"fmt"
	"strings"
)

// SuiteMarshaler is a wrapper around the Suite interface that provides a custom
// JSON and YAML marshaling implementation for the concrete types of Suite
// implementation. This helps to avoid duplicating metadata fields in the Suite
// concrete types. Every Suite implementation should embed this struct to ensure
// that the suite can be marshaled correctly.
type SuiteMarshaler struct {
	Marshal Suite
}

// String returns a string representation of the SuiteMarshaler.
func (t *SuiteMarshaler) String() string {
	if t.Marshal.Name() == "" {
		return ""
	}

	var reqs []string
	for _, r := range t.Marshal.Requirements() {
		reqs = append(reqs, r.Name)
	}
	requirements := strings.Join(reqs, ",")

	return fmt.Sprintf("%s\t%t\t%s\t%s", t.Marshal.Name(), t.Marshal.IsExclusive(), t.Marshal.Description(), requirements)
}

type SuiteMarshal struct {
	Name         string        `json:"name"`
	IsExclusive  bool          `json:"exclusive" yaml:"exclusive"`
	Description  string        `json:"description"`
	Requirements []Requirement `json:"requirements,omitempty" yaml:"requirements,omitempty"`
}

// MarshalJSON implements the json.Marshaler interface for SuiteMarshaler.
func (t *SuiteMarshaler) MarshalJSON() ([]byte, error) {
	return json.Marshal(SuiteMarshal{
		Name:         t.Marshal.Name(),
		Description:  t.Marshal.Description(),
		IsExclusive:  t.Marshal.IsExclusive(),
		Requirements: t.Marshal.Requirements(),
	})
}

// MarshalYAML implements the yaml.Marshaler interface for SuiteMarshaler.
func (t *SuiteMarshaler) MarshalYAML() (any, error) {
	return SuiteMarshal{
		Name:         t.Marshal.Name(),
		Description:  t.Marshal.Description(),
		IsExclusive:  t.Marshal.IsExclusive(),
		Requirements: t.Marshal.Requirements(),
	}, nil
}
