package suites

import (
	"encoding/json"
	"reflect"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestMarshalerString(t *testing.T) {
	testCases := []struct {
		name         string
		description  string
		suiteName    string
		exclusive    bool
		requirements []Requirement
		expected     string
	}{
		{
			name:         "non-exclusive suite",
			description:  "fake test suite",
			suiteName:    "node-capacity",
			exclusive:    false,
			requirements: []Requirement{{Name: "fake requirement"}},
			expected:     "node-capacity\tfalse\tfake test suite\tfake requirement",
		},
		{
			name:         "exclusive suite",
			description:  "fake test suite",
			suiteName:    "etcd-benchmark",
			exclusive:    true,
			requirements: []Requirement{{Name: "fake requirement"}},
			expected:     "etcd-benchmark\ttrue\tfake test suite\tfake requirement",
		},
		{
			name:         "empty suite name",
			description:  "",
			suiteName:    "",
			exclusive:    false,
			requirements: []Requirement{},
			expected:     "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			m := &SuiteMarshaler{Marshal: newFakeSuite(tc.suiteName, tc.description, tc.exclusive, tc.requirements)}
			if got := m.String(); got != tc.expected {
				t.Errorf("String() = %q, want %q", got, tc.expected)
			}
		})
	}
}

func TestMarshalerMarshalJSON(t *testing.T) {
	testCases := []struct {
		name         string
		description  string
		suiteName    string
		exclusive    bool
		requirements []Requirement
		expected     string
	}{
		{
			name:         "non-exclusive suite",
			description:  "fake test suite",
			suiteName:    "node-capacity",
			exclusive:    false,
			requirements: []Requirement{{Name: "fake requirement"}},
			expected:     `{"name":"node-capacity","exclusive":false,"description":"fake test suite","requirements":[{"name":"fake requirement"}]}`,
		},
		{
			name:         "exclusive suite",
			description:  "fake test suite",
			suiteName:    "etcd-benchmark",
			exclusive:    true,
			requirements: []Requirement{{Name: "fake requirement"}},
			expected:     `{"name":"etcd-benchmark","exclusive":true,"description":"fake test suite","requirements":[{"name":"fake requirement"}]}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			m := &SuiteMarshaler{Marshal: newFakeSuite(tc.suiteName, tc.description, tc.exclusive, tc.requirements)}

			// MarshalJSON returns an SuiteOutput struct, so assert on the encoded
			// form rather than on the concrete type.
			data, err := m.MarshalJSON()
			if err != nil {
				t.Fatalf("MarshalJSON() returned unexpected error: %v", err)
			}
			if string(data) != tc.expected {
				t.Errorf("MarshalJSON() = %s, want %s", data, tc.expected)
			}

			// The output must also be valid JSON that decodes to the same values.
			var decoded SuiteMarshal
			if err := json.Unmarshal(data, &decoded); err != nil {
				t.Fatalf("MarshalJSON() produced invalid JSON %s: %v", data, err)
			}
			if decoded.Name != tc.suiteName {
				t.Errorf("decoded name = %q, want %q", decoded.Name, tc.suiteName)
			}
			if decoded.Description != tc.description {
				t.Errorf("decoded name = %q, want %q", decoded.Description, tc.description)
			}
			if decoded.IsExclusive != tc.exclusive {
				t.Errorf("decoded readWrite = %t, want %t", decoded.IsExclusive, tc.exclusive)
			}
		})
	}
}

func TestMarshalerMarshalYAML(t *testing.T) {
	testCases := []struct {
		name         string
		description  string
		suiteName    string
		exclusive    bool
		requirements []Requirement
	}{
		{
			name:         "exclusive suite",
			description:  "fake test suite",
			suiteName:    "node-capacity",
			requirements: []Requirement{{Name: "fake requirement"}},
			exclusive:    false,
		},
		{
			name:         "exclusive suite",
			description:  "fake test suite",
			suiteName:    "etcd-benchmark",
			requirements: []Requirement{{Name: "fake requirement"}},
			exclusive:    true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			m := &SuiteMarshaler{Marshal: newFakeSuite(tc.suiteName, tc.description, tc.exclusive, tc.requirements)}
			v, err := m.MarshalYAML()
			if err != nil {
				t.Fatalf("MarshalYAML() returned unexpected error: %v", err)
			}

			data, err := yaml.Marshal(v)
			if err != nil {
				t.Fatalf("yaml.Marshal() returned unexpected error: %v", err)
			}

			var decoded SuiteMarshal
			if err := yaml.Unmarshal(data, &decoded); err != nil {
				t.Fatalf("yaml.Unmarshal() returned unexpected error: %v", err)
			}
			if decoded.Name != tc.suiteName {
				t.Errorf("decoded name = %q, want %q", decoded.Name, tc.suiteName)
			}
			if decoded.Description != tc.description {
				t.Errorf("decoded name = %q, want %q", decoded.Description, tc.description)
			}
			if decoded.IsExclusive != tc.exclusive {
				t.Errorf("decoded readWrite = %t, want %t", decoded.IsExclusive, tc.exclusive)
			}
			if !reflect.DeepEqual(decoded.Requirements, tc.requirements) {
				t.Errorf("decoded requirements = %v, want %v", decoded.Requirements, tc.requirements)
			}
		})
	}
}

func TestMarshalerRequirements(t *testing.T) {
	reqA := Requirement{Name: "req-a", Description: "first", MissingPolicy: RequirementMissingPolicyFail}
	reqB := Requirement{Name: "req-b", Description: "second", MissingPolicy: RequirementMissingPolicySkip}

	testCases := []struct {
		name         string
		requirements []Requirement
		wantString   string
		wantJSON     string
	}{
		{
			name:         "nil requirements leave an empty trailing column and are omitted from JSON",
			requirements: nil,
			wantString:   "name\tfalse\tdesc\t",
			wantJSON:     `{"name":"name","exclusive":false,"description":"desc"}`,
		},
		{
			name:         "empty requirements leave an empty trailing column and are omitted from JSON",
			requirements: []Requirement{},
			wantString:   "name\tfalse\tdesc\t",
			wantJSON:     `{"name":"name","exclusive":false,"description":"desc"}`,
		},
		{
			name:         "two requirements keep declared order",
			requirements: []Requirement{reqB, reqA},
			wantString:   "name\tfalse\tdesc\treq-b,req-a",
			wantJSON: `{"name":"name","exclusive":false,"description":"desc","requirements":[` +
				`{"name":"req-b","description":"second","missingPolicy":"skip"},` +
				`{"name":"req-a","description":"first","missingPolicy":"fail"}]}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			m := &SuiteMarshaler{Marshal: newFakeSuite("name", "desc", false, tc.requirements)}
			if got := m.String(); got != tc.wantString {
				t.Errorf("String() = %q, want %q", got, tc.wantString)
			}
			data, err := m.MarshalJSON()
			if err != nil {
				t.Fatalf("MarshalJSON() returned unexpected error: %v", err)
			}
			if string(data) != tc.wantJSON {
				t.Errorf("MarshalJSON() = %s, want %s", data, tc.wantJSON)
			}
		})
	}
}

// TestMarshalerYAMLRequirementsOmittedWhenEmpty pins that YAML, like JSON,
// drops the requirements key for nil and empty lists.
func TestMarshalerYAMLRequirementsOmittedWhenEmpty(t *testing.T) {
	testCases := []struct {
		name         string
		requirements []Requirement
	}{
		{name: "nil", requirements: nil},
		{name: "empty", requirements: []Requirement{}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			m := &SuiteMarshaler{Marshal: newFakeSuite("name", "desc", false, tc.requirements)}
			v, err := m.MarshalYAML()
			if err != nil {
				t.Fatalf("MarshalYAML() returned unexpected error: %v", err)
			}
			data, err := yaml.Marshal(v)
			if err != nil {
				t.Fatalf("yaml.Marshal() returned unexpected error: %v", err)
			}
			var keys map[string]any
			if err := yaml.Unmarshal(data, &keys); err != nil {
				t.Fatalf("yaml.Unmarshal() returned unexpected error: %v", err)
			}
			if _, ok := keys["requirements"]; ok {
				t.Errorf("YAML output has requirements key, want it omitted:\n%s", data)
			}
		})
	}
}

// TestMarshalerKeyNames checks that JSON and YAML agree on the key names for
// the exclusive flag and every Requirement field.
func TestMarshalerKeyNames(t *testing.T) {
	req := Requirement{Name: "req", Description: "a requirement", MissingPolicy: RequirementMissingPolicySkip}
	m := &SuiteMarshaler{Marshal: newFakeSuite("name", "desc", true, []Requirement{req})}

	jsonData, err := m.MarshalJSON()
	if err != nil {
		t.Fatalf("MarshalJSON() returned unexpected error: %v", err)
	}
	v, err := m.MarshalYAML()
	if err != nil {
		t.Fatalf("MarshalYAML() returned unexpected error: %v", err)
	}
	yamlData, err := yaml.Marshal(v)
	if err != nil {
		t.Fatalf("yaml.Marshal() returned unexpected error: %v", err)
	}

	want := map[string]any{
		"name":        "name",
		"exclusive":   true,
		"description": "desc",
		"requirements": []any{map[string]any{
			"name":          "req",
			"description":   "a requirement",
			"missingPolicy": "skip",
		}},
	}

	testCases := []struct {
		name      string
		data      []byte
		unmarshal func([]byte, any) error
	}{
		{name: "json", data: jsonData, unmarshal: json.Unmarshal},
		{name: "yaml", data: yamlData, unmarshal: yaml.Unmarshal},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var got map[string]any
			if err := tc.unmarshal(tc.data, &got); err != nil {
				t.Fatalf("unmarshal returned unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("decoded %s = %#v, want %#v", tc.name, got, want)
			}
		})
	}
}
