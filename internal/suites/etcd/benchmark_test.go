package etcd

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/harvester/hvperf/pkg/suites"
)

func TestNewBenchmarkOptions(t *testing.T) {
	toolsDir := "/tmp"
	want := &BenchmarkOptions{
		DefaultPrimaryContainerName:        "hvperf",
		EtcdBenchmarkLocalPath:             "/tmp/benchmark",
		EtcdctlLocalPath:                   "/tmp/etcdctl",
		EtcdNamespace:                      "kube-system",
		EtcdctlOutputFormat:                "simple",
		EtcdEndpoints:                      "https://127.0.0.1:2379",
		EtcdMetricsPath:                    "/metrics",
		EtcdMetricsPortName:                "metrics",
		EtcdMetricsScheme:                  "http",
		EtcdReadyTimeout:                   300 * time.Second,
		EtcdRemoteCopyTargetDir:            "/usr/local/bin/",
		EtcdRemoteTLSCertDir:               "/host/rancher/rke2/server/tls/etcd",
		JobActiveDeadline:                  3600 * time.Second,
		JobPodImageName:                    "registry.suse.com/bci/bci-base",
		JobPodImageTag:                     "15.7",
		JobPodNode:                         "",
		JobPodTTLAfterFinished:             300 * time.Second,
		JobPodReadyTimeout:                 3600 * time.Second,
		JobSuspend:                         false,
		MonitoringAddonName:                "rancher-monitoring",
		MonitoringNamespace:                "cattle-monitoring-system",
		MonitoringPodMonitorScrapeInterval: 10 * time.Second,
		MonitoringWaitPodMonitorTimeout:    600 * time.Second,
		NamespaceReadyTimeout:              300 * time.Second,
		CheckPerfLoadSize:                  "s",
		PutLoadSize:                        10000,
		PutKeySize:                         8,
		PutValSize:                         256,
		GRPCClientCount:                    1,
		GRPCConnCount:                      1,
	}
	got, err := NewBenchmarkOptions(suites.Options{
		"toolsDir": toolsDir,
	})
	if err != nil {
		t.Fatalf("NewBenchmarkOptions() returned an error: %v", err)
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("NewBenchmarkOptions() mismatch (-want +got):\n%s", diff)
	}
}

func TestNewBenchmarkOptionsOverride(t *testing.T) {
	if _, err := NewBenchmarkOptions(nil); err == nil {
		t.Fatalf("NewBenchmarkOptions() expected error for nil options, got nil")
	}

	want, err := NewBenchmarkOptions(suites.Options{
		"toolsDir": "/tmp",
	})
	if err != nil {
		t.Fatal(err)
	}
	want.PutLoadSize = 500 // suite default overridden
	want.EtcdEndpoints = "https://10.0.0.1:2379"
	want.JobPodImageTag = "v1" // global default overridden
	want.EtcdBenchmarkLocalPath = "/tmp/benchmark"
	want.EtcdctlLocalPath = "/tmp/etcdctl"

	got, err := NewBenchmarkOptions(suites.Options{
		"toolsDir":       "/tmp",
		"putLoadSize":    500,
		"etcdEndpoints":  "https://10.0.0.1:2379",
		"jobPodImageTag": "v1",
	})
	if err != nil {
		t.Fatalf("NewBenchmarkOptions() error = %v, want nil", err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("NewBenchmarkOptions() mismatch (-want +got):\n%s", diff)
	}
}

func TestNewBenchmarkOptionsToolsDir(t *testing.T) {
	t.Run("local paths derived from toolsDir", func(t *testing.T) {
		o, err := NewBenchmarkOptions(suites.Options{"toolsDir": "/tools"})
		if err != nil {
			t.Fatal(err)
		}
		if o.EtcdBenchmarkLocalPath != "/tools/benchmark" {
			t.Errorf("EtcdBenchmarkLocalPath = %q", o.EtcdBenchmarkLocalPath)
		}
		if o.EtcdctlLocalPath != "/tools/etcdctl" {
			t.Errorf("EtcdctlLocalPath = %q", o.EtcdctlLocalPath)
		}
	})

	t.Run("missing toolsDir errors", func(t *testing.T) {
		if _, err := NewBenchmarkOptions(suites.Options{}); err == nil {
			t.Fatal("want error")
		}
	})

	t.Run("non-string toolsDir errors", func(t *testing.T) {
		if _, err := NewBenchmarkOptions(suites.Options{"toolsDir": 1}); err == nil {
			t.Fatal("want error")
		}
	})
}

// fullBenchmarkOptions returns options with every field set to a non-zero value
// and fails if a field was missed, so new fields are covered by Clone tests.
func fullBenchmarkOptions(t *testing.T) *BenchmarkOptions {
	t.Helper()
	o := &BenchmarkOptions{}
	v := reflect.ValueOf(o).Elem()
	for i := range v.NumField() {
		f := v.Field(i)
		switch f.Kind() {
		case reflect.String:
			f.SetString("value-" + v.Type().Field(i).Name)
		case reflect.Bool:
			f.SetBool(true)
		case reflect.Int64: // time.Duration
			f.SetInt(int64(i+1) * int64(time.Second))
		case reflect.Uint64:
			f.SetUint(uint64(i + 1))
		}
	}
	for i := range v.NumField() {
		if v.Field(i).IsZero() {
			t.Fatalf("BenchmarkOptions.%s (%s) not populated; extend fullBenchmarkOptions and check Clone still deep-copies it",
				v.Type().Field(i).Name, v.Field(i).Kind())
		}
	}
	return o
}

func TestBenchmarkOptionsCloneEqualsOriginal(t *testing.T) {
	orig := fullBenchmarkOptions(t)
	clone := orig.Clone()
	if clone == orig {
		t.Fatal("Clone() returned the same pointer as the original")
	}
	if diff := cmp.Diff(orig, clone); diff != "" {
		t.Errorf("Clone() mismatch (-orig +clone):\n%s", diff)
	}
}

func TestBenchmarkOptionsCloneIsIndependent(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*BenchmarkOptions)
	}{
		{"PutLoadSize", func(o *BenchmarkOptions) { o.PutLoadSize = DefaultConcurrentLoadSize }},
		{"GRPCClientCount", func(o *BenchmarkOptions) { o.GRPCClientCount = DefaultConcurrentClientCount }},
		{"GRPCConnCount", func(o *BenchmarkOptions) { o.GRPCConnCount = DefaultConcurrentConnCount }},
		{"EtcdEndpoints", func(o *BenchmarkOptions) { o.EtcdEndpoints = "https://10.0.0.9:2379" }},
		{"MonitoringPodMonitorScrapeInterval", func(o *BenchmarkOptions) { o.MonitoringPodMonitorScrapeInterval = time.Hour }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			orig := fullBenchmarkOptions(t)
			want := *orig
			clone := orig.Clone()
			tc.mutate(clone)

			if diff := cmp.Diff(&want, orig); diff != "" {
				t.Errorf("mutating clone.%s changed the original (-want +got):\n%s", tc.name, diff)
			}
			if cmp.Equal(&want, clone) {
				t.Errorf("mutation of clone.%s had no effect; test is not exercising anything", tc.name)
			}
		})
	}
}
