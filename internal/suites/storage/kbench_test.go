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
		KBenchLimitCPU:       "4",
		KBenchLimitMem:       "512Mi",
		KBenchRequestCPU:     "4",
		KBenchRequestMem:     "256Mi",
		SidecarContainerName: "sidecar",

		PVCBoundTimeout:     300 * time.Second,
		PVCStorageClassName: "",
		PVCStorageSize:      "33Gi",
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
		KBenchLimitCPU:       "8",
		KBenchLimitMem:       "1024Mi",
		KBenchRequestCPU:     "4",
		KBenchRequestMem:     "512Mi",
		KBenchOutputFormat:   kbenchOutputFormatJSON,
		LatencyBlockSize:     "4K",
		LatencyIoDepth:       1,
		LatencyNumJobs:       1,
		Mode:                 ModeFull,
		PVCBoundTimeout:      time.Minute * 5,
		PVCStorageClassName:  "longhorn-sc",
		PVCStorageSize:       "330Gi",
		SidecarContainerName: "sidecar",
		TestSize:             "30G",
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("NewKBenchOptions() mismatch (-want +got):\n%s", diff)
	}
}

func TestNewKBenchOptionsOverrideInvalid(t *testing.T) {
	tests := []struct {
		name   string
		config string
	}{
		{name: "test size not smaller than PVC size", config: "storage-kbench:\n  testSize: 40G\n"},
		{name: "unparsable test size", config: "storage-kbench:\n  testSize: bogus\n"},
		{name: "unparsable kbench limit cpu", config: "storage-kbench:\n  kbenchLimitCPU: bogus\n"},
		{name: "unparsable kbench limit memory", config: "storage-kbench:\n  kbenchLimitMem: bogus\n"},
		{name: "unparsable kbench request cpu", config: "storage-kbench:\n  kbenchRequestCPU: bogus\n"},
		{name: "unparsable kbench request memory", config: "storage-kbench:\n  kbenchRequestMem: bogus\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(viper.Reset)
			viper.SetConfigType("yaml")
			if err := viper.ReadConfig(bytes.NewBufferString(tc.config)); err != nil {
				t.Fatalf("viper.ReadConfig() error = %v, want nil", err)
			}

			if _, err := NewKBenchOptions("storage-kbench"); err == nil {
				t.Error("NewKBenchOptions() error = nil, want error")
			}
		})
	}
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

func TestOptionsSchema(t *testing.T) {
	s := KBenchSuite{}
	got, err := s.OptionsSchema()
	if err != nil {
		t.Fatalf("OptionsSchema() error = %v, want nil", err)
	}

	want := suites.Options{
		"cpuIdleProf":         "disabled",
		"bandwidthBlockSize":  "128K",
		"bandwidthIoDepth":    16,
		"bandwidthNumJobs":    4,
		"iopsBlockSize":       "4K",
		"iopsIoDepth":         32,
		"iopsNumJobs":         4,
		"latencyBlockSize":    "4K",
		"latencyIoDepth":      1,
		"latencyNumJobs":      1,
		"mode":                "full",
		"testSize":            "30G",
		"kbenchImageName":     "longhornio/kbench",
		"kbenchImageTag":      "main-head",
		"kbenchLimitCPU":      "4",
		"kbenchLimitMem":      "512Mi",
		"kbenchRequestCPU":    "4",
		"kbenchRequestMem":    "256Mi",
		"pvcBoundTimeout":     "5m0s",
		"pvcStorageClassName": "",
		"pvcStorageSize":      "33Gi",
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("OptionsSchema() mismatch (-want +got):\n%s", diff)
	}
}
