package storage

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/harvester/hvperf/internal/suites/options"
	"github.com/harvester/hvperf/pkg/suites"
	"github.com/spf13/viper"
	"k8s.io/apimachinery/pkg/api/resource"
)

func TestNewKBenchOptions(t *testing.T) {
	got, err := NewKBenchOptions("storage-kbench")
	if err != nil {
		t.Fatalf("NewKBenchOptions() error = %v, want nil", err)
	}

	want := &KBenchOptions{
		GlobalOptions:      options.NewGlobalOptions(),
		CPUIdleProf:        CPUIdleProfDisabled,
		BandwidthBlockSize: "128K",
		BandwidthIoDepth:   16,
		BandwidthNumJobs:   4,
		IOPSBlockSize:      "4K",
		IOPSIoDepth:        32,
		IOPSNumJobs:        4,
		LatencyBlockSize:   "4K",
		LatencyIoDepth:     1,
		LatencyNumJobs:     1,
		Mode:               ModeFull,
		TestSize:           "30G",

		KBenchImageName:      "longhornio/kbench",
		KBenchImageTag:       "main-head",
		KBenchLimitCPU:       resource.MustParse("4"),
		KBenchLimitMem:       resource.MustParse("512Mi"),
		KBenchRequestCPU:     resource.MustParse("4"),
		KBenchRequestMem:     resource.MustParse("256Mi"),
		SidecarContainerName: "sidecar",

		PVCBoundTimeout:     300 * time.Second,
		PVCStorageClassName: "",
		PVCStorageSize:      resource.MustParse("33Gi"),
	}

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("NewKBenchOptions() mismatch (-want +got):\n%s", diff)
	}
}

func TestNewKBenchOptionsOverride(t *testing.T) {
	t.Cleanup(viper.Reset)

	// set the non-configurable fields directly
	viper.Set("outputFormat", "json")
	viper.Set("toolsDir", "/tmp")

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
storage-kbench:
  bandwidthBlockSize: 256K
  bandwidthIoDepth: 16
  bandwidthNumJobs: 4
  cpuIdleProf: disabled
  iopsBlockSize: 4K
  iopsIoDepth: 128
  iopsNumJobs: 8
  kbenchImageName: longhornio/kbench
  kbenchImageTag: v2.10
  kbenchLimitCPU: "8"
  kbenchLimitMem: 1024Mi
  kbenchRequestCPU: "4"
  kbenchRequestMem: 512Mi
  latencyBlockSize: 4K
  latencyIoDepth: 1
  latencyNumJobs: 1
  mode: full
  pvcBoundTimeout: 5m0s
  pvcStorageClassName: "longhorn-sc"
  pvcStorageSize: 330Gi
  testSize: 30G
`
	viper.SetConfigType("yaml")
	if err := viper.ReadConfig(bytes.NewBufferString(config)); err != nil {
		t.Fatalf("viper.ReadConfig() error = %v, want nil", err)
	}

	got, err := NewKBenchOptions("storage-kbench")
	if err != nil {
		t.Fatalf("NewKBenchOptions() error = %v, want nil", err)
	}

	want := &KBenchOptions{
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
		BandwidthBlockSize:   "256K",
		BandwidthIoDepth:     16,
		BandwidthNumJobs:     4,
		CPUIdleProf:          CPUIdleProfDisabled,
		IOPSBlockSize:        "4K",
		IOPSIoDepth:          128,
		IOPSNumJobs:          8,
		KBenchImageName:      "longhornio/kbench",
		KBenchImageTag:       "v2.10",
		KBenchLimitCPU:       resource.MustParse("8"),
		KBenchLimitMem:       resource.MustParse("1024Mi"),
		KBenchRequestCPU:     resource.MustParse("4"),
		KBenchRequestMem:     resource.MustParse("512Mi"),
		KBenchOutputFormat:   kbenchOutputFormatJSON,
		LatencyBlockSize:     "4K",
		LatencyIoDepth:       1,
		LatencyNumJobs:       1,
		Mode:                 ModeFull,
		PVCBoundTimeout:      time.Minute * 5,
		PVCStorageClassName:  "longhorn-sc",
		PVCStorageSize:       resource.MustParse("330Gi"),
		SidecarContainerName: "sidecar",
		TestSize:             "30G",
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("NewKBenchOptions() mismatch (-want +got):\n%s", diff)
	}
}

func TestNewKBenchOptionsOverrideInvalid(t *testing.T) {
	t.Run("test size not smaller than PVC size", func(t *testing.T) {
		t.Cleanup(viper.Reset)
		config := `storage-kbench:
  testSize: 40G
`
		viper.SetConfigType("yaml")
		if err := viper.ReadConfig(bytes.NewBufferString(config)); err != nil {
			t.Fatalf("viper.ReadConfig() error = %v, want nil", err)
		}

		if _, err := NewKBenchOptions("storage-kbench"); err == nil {
			t.Error("NewKBenchOptions() error = nil, want error")
		}
	})

	t.Run("unparsable test size", func(t *testing.T) {
		t.Cleanup(viper.Reset)
		config := `storage-kbench:
  testSize:  bogus
`
		viper.SetConfigType("yaml")
		if err := viper.ReadConfig(bytes.NewBufferString(config)); err != nil {
			t.Fatalf("viper.ReadConfig() error = %v, want nil", err)
		}

		if _, err := NewKBenchOptions("storage-kbench"); err == nil {
			t.Error("NewKBenchOptions() error = nil, want error")
		}
	})
}

// TestNewKBenchOptionsConfigSections covers how the global and suite sections are
// layered: unknown or non-configurable keys are rejected, the suite section
// beats global, and unset keys keep their defaults.
func TestNewKBenchOptionsConfigSections(t *testing.T) {
	tests := []struct {
		name              string
		config            string
		wantErrKey        string // lowercased key the error must name; "" means success
		jobActiveDeadline time.Duration
	}{
		{
			name:       "suite-only key under global is rejected",
			config:     "global:\n  testSize: 10G\n",
			wantErrKey: "testsize",
		},
		{
			name:       "non-configurable key in suite section is rejected",
			config:     "storage-kbench:\n  sidecarContainerName: x\n",
			wantErrKey: "sidecarcontainername",
		},
		{
			name:              "suite value beats global and unset keys keep defaults",
			config:            "global:\n  jobActiveDeadline: 10s\nstorage-kbench:\n  jobActiveDeadline: 20s\n",
			jobActiveDeadline: 20 * time.Second,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(viper.Reset)

			want, err := NewKBenchOptions("storage-kbench")
			if err != nil {
				t.Fatalf("NewKBenchOptions() with no config error = %v, want nil", err)
			}

			viper.SetConfigType("yaml")
			if err := viper.ReadConfig(bytes.NewBufferString(tc.config)); err != nil {
				t.Fatalf("viper.ReadConfig() error = %v, want nil", err)
			}
			got, err := NewKBenchOptions("storage-kbench")
			if tc.wantErrKey != "" {
				if err == nil || !strings.Contains(strings.ToLower(err.Error()), tc.wantErrKey) {
					t.Errorf("NewKBenchOptions() error = %v, want error naming %q", err, tc.wantErrKey)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewKBenchOptions() error = %v, want nil", err)
			}

			g := *want.GlobalOptions
			g.JobActiveDeadline = tc.jobActiveDeadline
			want.GlobalOptions = &g
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("NewKBenchOptions() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
