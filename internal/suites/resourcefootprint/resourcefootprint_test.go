package resourcefootprint

import (
	"bytes"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/harvester/hvperf/internal/suites/options"
	"github.com/harvester/hvperf/pkg/suites"
	"github.com/spf13/viper"
)

func TestNewResourceFootprintOptions(t *testing.T) {
	t.Cleanup(viper.Reset)

	config := `global:
  monitoringAddonName: rancher-monitoring-v2
  monitoringNamespace: cattle-monitoring-system-v2
`
	viper.SetConfigType("yaml")
	if err := viper.ReadConfig(bytes.NewBufferString(config)); err != nil {
		t.Fatalf("viper.ReadConfig() error = %v, want nil", err)
	}

	got, err := NewResourceFootprintOptions()
	if err != nil {
		t.Fatalf("NewResourceFootprintOptions() error = %v, want nil", err)
	}

	want := &resourceFootprintOptions{
		options.NewGlobalOptions(),
	}
	want.MonitoringAddonName = "rancher-monitoring-v2"
	want.MonitoringNamespace = "cattle-monitoring-system-v2"

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("NewResourceFootprintOptions() mismatch (-want +got):\n%s", diff)
	}
}

func TestOptionsSchema(t *testing.T) {
	s := ResourceFootprintSuite{}
	got, err := s.OptionsSchema()
	if err != nil {
		t.Fatalf("OptionsSchema() error = %v, want nil", err)
	}

	// no suite-level options are defined for this suite, so the expected schema is
	// an empty map.
	want := suites.Options{}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("OptionsSchema() mismatch (-want +got):\n%s", diff)
	}
}
