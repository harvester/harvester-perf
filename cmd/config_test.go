package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/harvester/hvperf/internal/suites/density"
	"github.com/harvester/hvperf/internal/suites/etcd"
	"github.com/harvester/hvperf/internal/suites/network"
	"github.com/harvester/hvperf/internal/suites/nodes"
	"github.com/harvester/hvperf/internal/suites/resourcefootprint"
	"github.com/harvester/hvperf/internal/suites/storage"
	"github.com/harvester/hvperf/pkg/suites"
	"github.com/spf13/viper"
	"go.yaml.in/yaml/v4"
)

// templateOutput returns what `hvperf config template` prints.
func templateOutput(t *testing.T) string {
	t.Helper()
	return captureStdout(t, configTemplate)
}

func TestAllOptionsSchemasIncludesGlobalAndEverySuite(t *testing.T) {
	schemas, err := allOptionsSchemas()
	if err != nil {
		t.Fatalf("allOptionsSchemas() error = %v, want nil", err)
	}

	// node-capacity and system-footprint have empty schemas but must still be listed.
	want := map[string]bool{"global": true, "node-capacity": true, "system-footprint": true}
	for _, s := range suites.All() {
		want[s.Name()] = true
	}
	for name := range want {
		t.Run(name, func(t *testing.T) {
			if _, ok := schemas[name]; !ok {
				t.Errorf("allOptionsSchemas() missing key %q", name)
			}
		})
	}
}

func TestConfigTemplateSections(t *testing.T) {
	schemas, err := allOptionsSchemas()
	if err != nil {
		t.Fatalf("allOptionsSchemas() error = %v, want nil", err)
	}

	var got map[string]any
	if err := yaml.Load([]byte(templateOutput(t)), &got); err != nil {
		t.Fatalf("yaml.Load(template) error = %v, want nil", err)
	}

	nonEmpty := 0
	for name, schema := range schemas {
		wantPresent := len(schema) > 0
		if wantPresent {
			nonEmpty++
		}
		t.Run(name, func(t *testing.T) {
			if _, ok := got[name]; ok != wantPresent {
				t.Errorf("template has section %q = %t, want %t (schema has %d keys)", name, ok, wantPresent, len(schema))
			}
		})
	}
	if len(got) != nonEmpty {
		t.Errorf("template has %d sections, want %d (one per non-empty schema):\n%v", len(got), nonEmpty, got)
	}
}

// TestConfigTemplateDecodesIntoEverySuiteOptions guards the contract between
// the yaml tags that build the template and the mapstructure decoding done by
// each suite's options constructor.
func TestConfigTemplateDecodesIntoEverySuiteOptions(t *testing.T) {
	tmpl := templateOutput(t)
	toolsDir := t.TempDir()

	tests := []struct {
		name string
		new  func() error
	}{
		{name: "vm-density", new: func() error { _, err := density.NewOptions("vm-density"); return err }},
		{name: "etcd-benchmark", new: func() error {
			_, err := etcd.NewBenchmarkOptions("etcd-benchmark", toolsDir, "")
			return err
		}},
		{name: "network-benchmark", new: func() error {
			_, err := network.NewNetworkOptions("network-benchmark", toolsDir, "")
			return err
		}},
		{name: "node-capacity", new: func() error { _, err := nodes.NewCapacityOptions("node-capacity"); return err }},
		{name: "system-footprint", new: func() error { _, err := resourcefootprint.NewResourceFootprintOptions(); return err }},
		{name: "storage-kbench", new: func() error { _, err := storage.NewKBenchOptions("storage-kbench"); return err }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(viper.Reset)
			viper.SetConfigType("yaml")
			if err := viper.ReadConfig(bytes.NewBufferString(tmpl)); err != nil {
				t.Fatalf("viper.ReadConfig(template) error = %v, want nil", err)
			}
			if err := tc.new(); err != nil {
				t.Errorf("options constructor with template config: error = %v, want nil", err)
			}
		})
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  string
		wantErr bool
	}{
		{name: "unknown global key", config: "global:\n  bogusKey: 1\n", wantErr: true},
		{name: "known global key", config: "global:\n  jobPodNode: n1\n"},
		{name: "empty section of suite with empty schema", config: "node-capacity: {}\n"},
		{name: "unknown suite", config: "unknown-suite:\n  a: 1\n", wantErr: true},
		{name: "unknown suite key", config: "vm-density:\n  bogusKey: 1\n", wantErr: true},
		{name: "known suite key", config: "vm-density:\n  maxVMs: 5\n"},
		{name: "empty file", config: ""},
		{name: "full template", config: templateOutput(t)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(viper.Reset)
			path := filepath.Join(t.TempDir(), "hvperf.yaml")
			if err := os.WriteFile(path, []byte(tc.config), 0o600); err != nil {
				t.Fatalf("os.WriteFile() error = %v", err)
			}
			orig := configFilePath
			configFilePath = path
			t.Cleanup(func() { configFilePath = orig })

			err := configValidate()
			if (err != nil) != tc.wantErr {
				t.Errorf("configValidate() error = %v, wantErr %t", err, tc.wantErr)
			}
		})
	}
}
