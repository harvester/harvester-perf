package etcd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/harvester/hvperf/internal/suites/options"
	"github.com/harvester/hvperf/pkg/suites"
	"github.com/spf13/viper"
)

func TestNewBenchmarkOptions(t *testing.T) {
	toolsDir := "/tmp"
	want := &BenchmarkOptions{
		GlobalOptions: &options.GlobalOptions{
			EtcdNamespace:                      "kube-system",
			EtcdReadyTimeout:                   300 * time.Second,
			JobActiveDeadline:                  3600 * time.Second,
			JobPodImageName:                    "registry.suse.com/bci/bci-base",
			JobPodImageTag:                     "15.7",
			JobPodNode:                         "",
			JobPodTTLAfterFinished:             300 * time.Second,
			JobPodReadyTimeout:                 3600 * time.Second,
			JobSuspend:                         false,
			LonghornNamespace:                  "longhorn-system",
			MonitoringAddonName:                "rancher-monitoring",
			MonitoringNamespace:                "cattle-monitoring-system",
			MonitoringPodMonitorScrapeInterval: 10 * time.Second,
			MonitoringWaitPodMonitorTimeout:    600 * time.Second,
			NamespaceReadyTimeout:              300 * time.Second,
			PrimaryContainerName:               suites.DefaultPrimaryContainerName,
		},
		EtcdBenchmarkLocalPath:  "/tmp/benchmark",
		EtcdctlLocalPath:        "/tmp/etcdctl",
		EtcdctlOutputFormat:     "simple",
		EtcdEndpoints:           "https://127.0.0.1:2379",
		EtcdMetricsPath:         "/metrics",
		EtcdMetricsPortName:     "metrics",
		EtcdMetricsScheme:       "http",
		EtcdRemoteCopyTargetDir: "/usr/local/bin/",
		EtcdRemoteTLSCertDir:    "/host/rancher/rke2/server/tls/etcd",
		CheckPerfLoadSize:       "s",
		PutLoadSize:             10000,
		PutKeySize:              8,
		PutValSize:              256,
		GRPCClientCount:         1,
		GRPCConnCount:           1,
	}
	got, err := NewBenchmarkOptions("etcd-benchmark", toolsDir, "")
	if err != nil {
		t.Fatalf("NewBenchmarkOptions() returned an error: %v", err)
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("NewBenchmarkOptions() mismatch (-want +got):\n%s", diff)
	}
}

func TestNewBenchmarkOptionsOverride(t *testing.T) {
	t.Cleanup(viper.Reset)
	jsonFormat := "json"
	toolsDir := "/tmp"

	// read the configurable ones from a string
	config := `etcd-benchmark:
  checkPerfLoadSize: l
  etcdEndpoints: https://10.0.0.1:2379
  etcdMetricsPath: /metrics
  etcdMetricsPortName: metrics
  etcdMetricsScheme: https
  grpcClientCount: 10
  grpcConnCount: 10
  putKeySize: 16
  putLoadSize: 20000
  putValSize: 512
global:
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

	got, err := NewBenchmarkOptions("etcd-benchmark", toolsDir, jsonFormat)
	if err != nil {
		t.Fatalf("NewBenchmarkOptions() error = %v, want nil", err)
	}

	want := &BenchmarkOptions{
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
		EtcdctlOutputFormat:       "json",
		EtcdEndpoints:             "https://10.0.0.1:2379",
		EtcdMetricsPath:           "/metrics",
		EtcdMetricsPortName:       "metrics",
		EtcdMetricsScheme:         "https",
		EtcdRemoteCopyTargetDir:   "/usr/local/bin/",
		EtcdRemoteTLSCertDir:      "/host/rancher/rke2/server/tls/etcd",
		CheckPerfLoadSize:         "l",
		PutLoadSize:               20000,
		PutKeySize:                16,
		PutValSize:                512,
		GRPCClientCount:           10,
		GRPCConnCount:             10,
		EtcdBenchmarkLocalPath:    filepath.Join("/tmp", "benchmark"),
		EtcdBenchmarkOutputFormat: etcdBenchmarkOutputFormatPerfdash,
		EtcdctlLocalPath:          filepath.Join("/tmp", "etcdctl"),
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("NewBenchmarkOptions() mismatch (-want +got):\n%s", diff)
	}
}

// TestNewBenchmarkOptionsConfigSections covers how the global and suite sections are
// layered: unknown or non-configurable keys are rejected, the suite section
// beats global, and unset keys keep their defaults.
func TestNewBenchmarkOptionsConfigSections(t *testing.T) {
	tests := []struct {
		name              string
		config            string
		wantErrKey        string // lowercased key the error must name; "" means success
		jobActiveDeadline time.Duration
	}{
		{
			name:       "suite-only key under global is rejected",
			config:     "global:\n  putLoadSize: 1\n",
			wantErrKey: "putloadsize",
		},
		{
			name:       "non-configurable key in suite section is rejected",
			config:     "etcd-benchmark:\n  etcdRemoteCopyTargetDir: x\n",
			wantErrKey: "etcdremotecopytargetdir",
		},
		{
			name:              "suite value beats global and unset keys keep defaults",
			config:            "global:\n  jobActiveDeadline: 10s\netcd-benchmark:\n  jobActiveDeadline: 20s\n",
			jobActiveDeadline: 20 * time.Second,
		},
	}
	toolsDir := "/tmp"
	for _, tc := range tests {
		want, err := NewBenchmarkOptions("etcd-benchmark", toolsDir, "")
		if err != nil {
			t.Fatalf("NewBenchmarkOptions() error = %v, want nil", err)
		}

		t.Run(tc.name, func(t *testing.T) {
			// read the config overrides from string
			t.Cleanup(viper.Reset)
			viper.SetConfigType("yaml")
			if err := viper.ReadConfig(bytes.NewBufferString(tc.config)); err != nil {
				t.Fatalf("viper.ReadConfig() error = %v, want nil", err)
			}

			// the constructor applies the overrides in viper
			got, err := NewBenchmarkOptions("etcd-benchmark", toolsDir, "")
			if tc.wantErrKey != "" {
				if err == nil || !strings.Contains(strings.ToLower(err.Error()), tc.wantErrKey) {
					t.Errorf("NewBenchmarkOptions() error = %v, want error naming %q", err, tc.wantErrKey)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewBenchmarkOptions() error = %v, want nil", err)
			}

			g := *want.GlobalOptions
			g.JobActiveDeadline = tc.jobActiveDeadline
			want.GlobalOptions = &g
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("NewBenchmarkOptions() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestOptionsSchema(t *testing.T) {
	t.Cleanup(viper.Reset)
	viper.Set("toolsDir", "/tmp")

	s := &BenchmarkSuite{}
	got, err := s.OptionsSchema()
	if err != nil {
		t.Fatalf("OptionsSchema() error = %v, want nil", err)
	}

	want := suites.Options{
		"etcdEndpoints":       "https://127.0.0.1:2379",
		"etcdMetricsPath":     "/metrics",
		"etcdMetricsPortName": "metrics",
		"etcdMetricsScheme":   "http",
		"checkPerfLoadSize":   "s",
		"putLoadSize":         10000,
		"putKeySize":          8,
		"putValSize":          256,
		"grpcClientCount":     1,
		"grpcConnCount":       1,
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("OptionsSchema() mismatch (-want +got):\n%s", diff)
	}
}
