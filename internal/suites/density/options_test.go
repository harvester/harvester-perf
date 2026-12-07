package density

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/harvester/hvperf/internal/suites/options"
	"github.com/harvester/hvperf/pkg/resource"
	"github.com/harvester/hvperf/pkg/suites"
	"github.com/spf13/viper"
)

func TestDecodeOptionsOverridesProvidedFields(t *testing.T) {
	t.Run("override multiple fields", func(t *testing.T) {
		t.Cleanup(viper.Reset)
		config := `vm-density:
  batchWaitTimeout: 100s
  maxVMs: 2000
  vmi:
    containerDisk: quay.io/kubevirt/ubuntu-demo:latest
    requestCPU:    200m
    requestMemory: 128Mi
`
		viper.SetConfigType("yaml")
		if err := viper.ReadConfig(bytes.NewBufferString(config)); err != nil {
			t.Fatalf("viper.ReadConfig() error = %v, want nil", err)
		}

		got, err := NewOptions("vm-density")
		if err != nil {
			t.Fatalf("NewOptions() error = %v, want nil", err)
		}

		want := Options{
			GlobalOptions:    options.NewGlobalOptions(),
			BatchSize:        10,
			BatchWaitTimeout: 100 * time.Second,
			MaxVMs:           2000,
			VMI: resource.VMI{
				ContainerDisk: "quay.io/kubevirt/ubuntu-demo:latest",
				RequestMemory: "128Mi",
				RequestCPU:    "200m",
			},
		}

		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("NewOptions() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("override resource limits", func(t *testing.T) {
		t.Cleanup(viper.Reset)
		config := `vm-density:
  vmi:
    limitCPU: "0.5"
    limitMemory: 256Mi
`
		viper.SetConfigType("yaml")
		if err := viper.ReadConfig(bytes.NewBufferString(config)); err != nil {
			t.Fatalf("viper.ReadConfig() error = %v, want nil", err)
		}

		got, err := NewOptions("vm-density")
		if err != nil {
			t.Fatalf("NewOptions() error = %v, want nil", err)
		}

		want := Options{
			GlobalOptions:    options.NewGlobalOptions(),
			BatchSize:        10,
			BatchWaitTimeout: 5 * time.Minute,
			MaxVMs:           100,
			VMI: resource.VMI{
				ContainerDisk: "quay.io/kubevirt/cirros-container-disk-demo:latest",
				LimitMemory:   "256Mi",
				LimitCPU:      "0.5",
				RequestMemory: "90Mi",
				RequestCPU:    "100m",
			},
		}

		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("NewOptions() mismatch (-want +got):\n%s", diff)
		}
	})
}

// TestNewOptionsConfigSections covers how the global and suite sections are
// layered: unknown or non-configurable keys are rejected, the suite section
// beats global, and unset keys keep their defaults.
func TestNewOptionsConfigSections(t *testing.T) {
	tests := []struct {
		name              string
		config            string
		wantErrKey        string // lowercased key the error must name; "" means success
		jobActiveDeadline time.Duration
	}{
		{
			name:       "suite-only key under global is rejected",
			config:     "global:\n  batchSize: 5\n",
			wantErrKey: "batchsize",
		},
		{
			name:       "non-configurable key in suite section is rejected",
			config:     "vm-density:\n  primaryContainerName: x\n",
			wantErrKey: "primarycontainername",
		},
		{
			name:              "suite value beats global and unset keys keep defaults",
			config:            "global:\n  jobActiveDeadline: 10s\nvm-density:\n  jobActiveDeadline: 20s\n",
			jobActiveDeadline: 20 * time.Second,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(viper.Reset)

			want, err := NewOptions("vm-density")
			if err != nil {
				t.Fatalf("NewOptions() with no config error = %v, want nil", err)
			}

			viper.SetConfigType("yaml")
			if err := viper.ReadConfig(bytes.NewBufferString(tc.config)); err != nil {
				t.Fatalf("viper.ReadConfig() error = %v, want nil", err)
			}
			got, err := NewOptions("vm-density")
			if tc.wantErrKey != "" {
				if err == nil || !strings.Contains(strings.ToLower(err.Error()), tc.wantErrKey) {
					t.Errorf("NewOptions() error = %v, want error naming %q", err, tc.wantErrKey)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewOptions() error = %v, want nil", err)
			}

			g := *want.GlobalOptions
			g.JobActiveDeadline = tc.jobActiveDeadline
			want.GlobalOptions = &g
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("NewOptions() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestOptionsSchema(t *testing.T) {
	s := DensitySuite{}
	actual, err := s.OptionsSchema()
	if err != nil {
		t.Fatalf("OptionsSchema() error = %v, want nil", err)
	}

	want := suites.Options{
		"batchSize":        10,
		"batchWaitTimeout": "5m0s",
		"maxVMs":           100,
		"vmi": suites.Options{
			"containerDisk": "quay.io/kubevirt/cirros-container-disk-demo:latest",
			"limitCPU":      "",
			"limitMemory":   "",
			"requestCPU":    "100m",
			"requestMemory": "90Mi",
		},
	}

	if diff := cmp.Diff(want, actual); diff != "" {
		t.Errorf("OptionsSchema() mismatch (-want +got):\n%s", diff)
	}
}
