package options_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/harvester/hvperf/internal/suites/options"
	"github.com/spf13/viper"
	"k8s.io/apimachinery/pkg/api/resource"
)

func readConfig(t *testing.T, config string) {
	t.Helper()
	viper.SetConfigType("yaml")
	if err := viper.ReadConfig(bytes.NewBufferString(config)); err != nil {
		t.Fatalf("viper.ReadConfig() error = %v, want nil", err)
	}
}

func TestDecodeKeyRejectsNonPointer(t *testing.T) {
	t.Cleanup(viper.Reset)
	readConfig(t, "s:\n  a: 1\n")

	var out struct{ A int }
	if err := options.DecodeKey("s", out); err == nil {
		t.Error("DecodeKey(non-pointer) error = nil, want error")
	}
}

func TestDecodeKeyRejectsUnknownKey(t *testing.T) {
	t.Cleanup(viper.Reset)
	readConfig(t, "s:\n  a: 1\n  bogusKey: 2\n")

	var out struct{ A int }
	err := options.DecodeKey("s", &out)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "boguskey") {
		t.Errorf("DecodeKey() error = %v, want error naming boguskey", err)
	}
}

func TestDecodeKeyRejectsIgnoredFieldAndKeepsDefault(t *testing.T) {
	t.Cleanup(viper.Reset)
	readConfig(t, "s:\n  internal: overridden\n")

	out := struct {
		A        int
		Internal string `mapstructure:"-"`
	}{Internal: "default"}
	err := options.DecodeKey("s", &out)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "internal") {
		t.Errorf("DecodeKey() error = %v, want error naming internal", err)
	}
	if out.Internal != "default" {
		t.Errorf("Internal = %q, want %q", out.Internal, "default")
	}
}

func TestDecodeKeyQuantity(t *testing.T) {
	tests := []struct {
		name    string
		value   string // YAML scalar, so 4 is an int and 0.5 a float64
		want    string // "" means zero Quantity
		wantErr bool
	}{
		{name: "empty string gives zero quantity", value: `""`},
		{name: "suffixed string parses", value: "1Gi", want: "1Gi"},
		{name: "int parses", value: "4", want: "4"},
		{name: "float parses", value: "0.5", want: "500m"},
		{name: "unparsable string errors", value: "bogus", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(viper.Reset)
			readConfig(t, "s:\n  q: "+tc.value+"\n")

			var out struct{ Q resource.Quantity }
			err := options.DecodeKey("s", &out)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("DecodeKey() error = nil, want error (got %v)", out.Q.String())
				}
				return
			}
			if err != nil {
				t.Fatalf("DecodeKey() error = %v, want nil", err)
			}
			if tc.want == "" {
				if !out.Q.IsZero() {
					t.Errorf("Q = %v, want zero", out.Q.String())
				}
				return
			}
			if want := resource.MustParse(tc.want); out.Q.Cmp(want) != 0 {
				t.Errorf("Q = %v, want %v", out.Q.String(), want.String())
			}
		})
	}
}
