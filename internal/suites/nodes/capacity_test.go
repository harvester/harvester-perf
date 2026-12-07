package nodes

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/harvester/hvperf/internal/suites/options"
	"github.com/harvester/hvperf/pkg/suites"
	"github.com/spf13/viper"
)

func TestNewCapacityOptions(t *testing.T) {
	got, err := NewCapacityOptions("node-capacity")
	if err != nil {
		t.Fatalf("NewCapacityOptions() error = %v, want nil", err)
	}
	want := &CapacityOptions{
		GlobalOptions: options.NewGlobalOptions(),
	}
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("NewCapacityOptions() mismatch (-want +got):\n%s", diff)
	}
}

func TestNewCapacityOptionsOverride(t *testing.T) {
	t.Cleanup(viper.Reset)

	// set the non-configurable fields directly
	viper.Set("outputFormat", "json")

	// read the configurable ones from a string
	config := `global:
  etcdNamespace: kube-system
  etcdReadyTimeout: 15m0s
  jobActiveDeadline: 2h0m0s
  jobPodImageName: ubuntu
  jobPodImageTag: "v1"
  jobPodReadyTimeout: 2h0m0s
  jobPodTTLAfterFinished: 10m0s
  jobSuspend: false
  longhornNamespace: longhorn-system
  monitoringAddonName: rancher-monitoring
  monitoringNamespace: cattle-monitoring-system
  monitoringPodMonitorScrapeInterval: 20s
  monitoringWaitPodMonitorTimeout: 20m0s
  namespaceReadyTimeout: 15m0s
`
	viper.SetConfigType("yaml")
	if err := viper.ReadConfig(bytes.NewBufferString(config)); err != nil {
		t.Fatalf("viper.ReadConfig() error = %v, want nil", err)
	}

	want := &CapacityOptions{
		GlobalOptions: &options.GlobalOptions{
			EtcdNamespace:                      "kube-system",
			EtcdReadyTimeout:                   time.Minute * 15,
			JobActiveDeadline:                  time.Hour * 2,
			JobPodImageName:                    "ubuntu",
			JobPodImageTag:                     "v1",
			JobPodReadyTimeout:                 time.Hour * 2,
			JobPodTTLAfterFinished:             time.Minute * 10,
			JobSuspend:                         false,
			LonghornNamespace:                  "longhorn-system",
			MonitoringAddonName:                "rancher-monitoring",
			MonitoringNamespace:                "cattle-monitoring-system",
			MonitoringPodMonitorScrapeInterval: time.Second * 20,
			MonitoringWaitPodMonitorTimeout:    time.Minute * 20,
			NamespaceReadyTimeout:              time.Minute * 15,
			PrimaryContainerName:               suites.DefaultPrimaryContainerName,
		},
		LsblkOutputFormat: lsblkOutputFormatJSON,
	}

	got, err := NewCapacityOptions("node-capacity")
	if err != nil {
		t.Fatalf("NewCapacityOptions() error = %v, want nil", err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("NewCapacityOptions() mismatch (-want +got):\n%s", diff)
	}
}

// TestNewCapacityOptionsConfigSections covers how the global and suite sections are
// layered: unknown or non-configurable keys are rejected, the suite section
// beats global, and unset keys keep their defaults.
func TestNewCapacityOptionsConfigSections(t *testing.T) {
	tests := []struct {
		name              string
		config            string
		wantErrKey        string // lowercased key the error must name; "" means success
		jobActiveDeadline time.Duration
	}{
		{
			name:       "suite-only key under global is rejected",
			config:     "global:\n  lsblkOutputFormat: json\n",
			wantErrKey: "lsblkoutputformat",
		},
		{
			name:       "non-configurable key in suite section is rejected",
			config:     "node-capacity:\n  lsblkOutputFormat: x\n",
			wantErrKey: "lsblkoutputformat",
		},
		{
			name:              "suite value beats global and unset keys keep defaults",
			config:            "global:\n  jobActiveDeadline: 10s\nnode-capacity:\n  jobActiveDeadline: 20s\n",
			jobActiveDeadline: 20 * time.Second,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(viper.Reset)

			want, err := NewCapacityOptions("node-capacity")
			if err != nil {
				t.Fatalf("NewCapacityOptions() with no config error = %v, want nil", err)
			}

			viper.SetConfigType("yaml")
			if err := viper.ReadConfig(bytes.NewBufferString(tc.config)); err != nil {
				t.Fatalf("viper.ReadConfig() error = %v, want nil", err)
			}
			got, err := NewCapacityOptions("node-capacity")
			if tc.wantErrKey != "" {
				if err == nil || !strings.Contains(strings.ToLower(err.Error()), tc.wantErrKey) {
					t.Errorf("NewCapacityOptions() error = %v, want error naming %q", err, tc.wantErrKey)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewCapacityOptions() error = %v, want nil", err)
			}

			g := *want.GlobalOptions
			g.JobActiveDeadline = tc.jobActiveDeadline
			want.GlobalOptions = &g
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("NewCapacityOptions() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestOptionsSchema(t *testing.T) {
	s := NodeCapacitySuite{}
	actual, err := s.OptionsSchema()
	if err != nil {
		t.Fatalf("OptionsSchema() error = %v, want nil", err)
	}

	// capacity test has no configurable suite-level options, so the schema should
	// be empty
	want := suites.Options{}
	if diff := cmp.Diff(want, actual); diff != "" {
		t.Errorf("OptionsSchema() mismatch (-want +got):\n%s", diff)
	}
}
