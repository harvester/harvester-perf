package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name    string
		config  string
		wantErr string // exact message; "" means nil
	}{
		{name: "empty config", config: ""},
		{name: "empty global section", config: "global:\n"},
		{name: "global with known key", config: "global:\n  jobPodImageTag: x\n"},
		{name: "registered suite section", config: "storage-kbench:\n  testSize: 10G\n"},
		{
			name:    "unknown section",
			config:  "typo-suite:\n  a: 1\n",
			wantErr: "unknown configuration keys: typo-suite",
		},
		{
			name:    "two unknown sections are sorted",
			config:  "zeta:\n  a: 1\nalpha:\n  b: 2\n",
			wantErr: "unknown configuration keys: alpha, zeta",
		},
		{
			name:    "root toolsDir",
			config:  "toolsDir: /x\n",
			wantErr: "unknown configuration keys: toolsdir",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(viper.Reset)
			viper.SetConfigType("yaml")
			if err := viper.ReadConfig(bytes.NewBufferString(tc.config)); err != nil {
				t.Fatalf("viper.ReadConfig() error = %v, want nil", err)
			}

			err := validateConfig()
			if tc.wantErr == "" {
				if err != nil {
					t.Errorf("validateConfig() error = %v, want nil", err)
				}
				return
			}
			// viper lowercases keys; compare case-insensitively so a
			// case-preserving change does not break this test.
			if err == nil || !strings.EqualFold(err.Error(), tc.wantErr) {
				t.Errorf("validateConfig() error = %v, want %q", err, tc.wantErr)
			}
		})
	}
}
