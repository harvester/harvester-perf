package network

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"

	"github.com/google/go-cmp/cmp"
	"github.com/harvester/hvperf/internal/suites/options"
	"github.com/harvester/hvperf/pkg/suites"
	"github.com/spf13/viper"
)

func podWithIPs(ips ...string) *corev1.Pod {
	p := &corev1.Pod{}
	for _, ip := range ips {
		p.Status.PodIPs = append(p.Status.PodIPs, corev1.PodIP{IP: ip})
	}
	return p
}

func TestPodIPByIPFamily(t *testing.T) {
	testCases := []struct {
		name    string
		pod     *corev1.Pod
		family  IPFamilyOption
		want    string
		wantErr string
	}{
		{name: "v4 only, want v4", pod: podWithIPs("10.0.0.1"), family: IPv4, want: "10.0.0.1"},
		{name: "v6 only, want v6", pod: podWithIPs("fd00::1"), family: IPv6, want: "fd00::1"},
		{name: "dual stack v4 first, want v4", pod: podWithIPs("10.0.0.1", "fd00::1"), family: IPv4, want: "10.0.0.1"},
		{name: "dual stack v4 first, want v6", pod: podWithIPs("10.0.0.1", "fd00::1"), family: IPv6, want: "fd00::1"},
		{name: "dual stack v6 first, want v4", pod: podWithIPs("fd00::1", "10.0.0.1"), family: IPv4, want: "10.0.0.1"},
		{name: "dual stack v6 first, want v6", pod: podWithIPs("fd00::1", "10.0.0.1"), family: IPv6, want: "fd00::1"},
		{name: "v4 only, want v6", pod: podWithIPs("10.0.0.1"), family: IPv6, wantErr: "no server pod IP found"},
		{name: "v6 only, want v4", pod: podWithIPs("fd00::1"), family: IPv4, wantErr: "no server pod IP found"},
		{name: "no IPs", pod: podWithIPs(), family: IPv4, wantErr: "no server pod IP found"},
		{name: "unparsable IP", pod: podWithIPs("not-an-ip"), family: IPv4, wantErr: "failed to parse"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := podIPByIPFamily(tc.pod, tc.family)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNewNetworkOptions(t *testing.T) {
	toolsDir := "/tools"
	t.Run("local paths derived from toolsDir", func(t *testing.T) {
		o, err := NewNetworkOptions("network-benchmark", toolsDir, "")
		if err != nil {
			t.Fatal(err)
		}
		if o.NetPerfClientLocalPath != "/tools/netperf" {
			t.Errorf("NetPerfClientLocalPath = %q", o.NetPerfClientLocalPath)
		}
		if o.NetPerfServerLocalPath != "/tools/netserver" {
			t.Errorf("NetPerfServerLocalPath = %q", o.NetPerfServerLocalPath)
		}
		if o.IPerfBinLocalPath != "/tools/iperf3" {
			t.Errorf("IPerfBinLocalPath = %q", o.IPerfBinLocalPath)
		}
	})

	t.Run("defaults decode into struct fields", func(t *testing.T) {
		o, err := NewNetworkOptions("network-benchmark", toolsDir, "")
		if err != nil {
			t.Fatal(err)
		}
		if o.NetPerfIPFamily != IPv4 {
			t.Errorf("NetPerfIPFamily = %q, want %q", o.NetPerfIPFamily, IPv4)
		}
		if o.NetPerfTestStartWaitSeconds != 2 {
			t.Errorf("NetPerfTestStartWaitSeconds = %d, want 2", o.NetPerfTestStartWaitSeconds)
		}
		if o.NetPerfTestLengthSeconds != 10 {
			t.Errorf("NetPerfTestLengthSeconds = %d, want 10", o.NetPerfTestLengthSeconds)
		}
		if o.NetPerfRemoteCopyTargetDir != "/usr/local/bin/" {
			t.Errorf("NetPerfRemoteCopyTargetDir = %q", o.NetPerfRemoteCopyTargetDir)
		}
		if o.IPerfIPFamily != IPv4 {
			t.Errorf("IPerfIPFamily = %q, want %q", o.IPerfIPFamily, IPv4)
		}
		if o.IPerfClientMessageSizeBytes != 1024 {
			t.Errorf("IPerfClientMessageSizeBytes = %d, want 1024", o.IPerfClientMessageSizeBytes)
		}
		if o.IPerfClientParallelStreams != 1 {
			t.Errorf("IPerfClientParallelStreams = %d, want 1", o.IPerfClientParallelStreams)
		}
		if o.IPerfServerPort != 22865 {
			t.Errorf("IPerfServerPort = %d, want 22865", o.IPerfServerPort)
		}
		if o.IPerfTestDurationSeconds != 10 {
			t.Errorf("IPerfTestDurationSeconds = %d, want 10", o.IPerfTestDurationSeconds)
		}
		if o.IPerfRemoteCopyTargetDir != "/usr/local/bin/" {
			t.Errorf("IPerfRemoteCopyTargetDir = %q", o.IPerfRemoteCopyTargetDir)
		}
	})
}

func TestNewNetworkOptionsOverride(t *testing.T) {
	t.Cleanup(viper.Reset)
	t.Run("override beats defaults", func(t *testing.T) {
		jsonFormat := "json"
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
network-benchmark:
  iPerfClientMessageSizeBytes: 65507
  iPerfClientParallelStreams: 4
  iPerfIPFamily: "-4"
  iPerfServerPort: 22700
  iPerfTestDurationSeconds: 20
  netPerfIPFamily: "-4"
  netPerfTestLengthSeconds: 60
  netPerfTestStartWaitSeconds: 2
`
		viper.SetConfigType("yaml")
		if err := viper.ReadConfig(bytes.NewBufferString(config)); err != nil {
			t.Fatalf("viper.ReadConfig() error = %v, want nil", err)
		}

		got, err := NewNetworkOptions("network-benchmark", "/tmp", jsonFormat)
		if err != nil {
			t.Fatal(err)
		}

		want := &NetworkOptions{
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
			IPerfBinLocalPath:           filepath.Join("/tmp", "iperf3"),
			IPerfClientMessageSizeBytes: 65507,
			IPerfClientParallelStreams:  4,
			IPerfIPFamily:               IPv4,
			IPerfOutputFormat:           "-J",
			IPerfRemoteCopyTargetDir:    "/usr/local/bin/",
			IPerfServerPort:             22700,
			IPerfTestDurationSeconds:    20,

			NetPerfIPFamily:             IPv4,
			NetPerfClientLocalPath:      filepath.Join("/tmp", "netperf"),
			NetPerfOutputFormat:         "-k",
			NetPerfServerLocalPath:      filepath.Join("/tmp", "netserver"),
			NetPerfRemoteCopyTargetDir:  "/usr/local/bin/",
			NetPerfTestLengthSeconds:    60,
			NetPerfTestStartWaitSeconds: 2,
		}

		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("NewNetworkOptions() mismatch (-want +got):\n%s", diff)
		}
	})
}

// TestNewNetworkOptionsConfigSections covers how the global and suite sections are
// layered: unknown or non-configurable keys are rejected, the suite section
// beats global, and unset keys keep their defaults.
func TestNewNetworkOptionsConfigSections(t *testing.T) {
	tests := []struct {
		name              string
		config            string
		wantErrKey        string // lowercased key the error must name; "" means success
		jobActiveDeadline time.Duration
	}{
		{
			name:       "suite-only key under global is rejected",
			config:     "global:\n  iPerfServerPort: 1\n",
			wantErrKey: "iperfserverport",
		},
		{
			name:       "non-configurable key in suite section is rejected",
			config:     "network-benchmark:\n  iPerfBinLocalPath: x\n",
			wantErrKey: "iperfbinlocalpath",
		},
		{
			name:              "suite value beats global and unset keys keep defaults",
			config:            "global:\n  jobActiveDeadline: 10s\nnetwork-benchmark:\n  jobActiveDeadline: 20s\n",
			jobActiveDeadline: 20 * time.Second,
		},
	}
	toolsDir := "/tmp"
	for _, tc := range tests {
		want, err := NewNetworkOptions("network-benchmark", toolsDir, "")
		if err != nil {
			t.Fatalf("NewNetworkOptions() with no config error = %v, want nil", err)
		}

		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(viper.Reset)
			viper.SetConfigType("yaml")
			if err := viper.ReadConfig(bytes.NewBufferString(tc.config)); err != nil {
				t.Fatalf("viper.ReadConfig() error = %v, want nil", err)
			}

			got, err := NewNetworkOptions("network-benchmark", toolsDir, "")
			if tc.wantErrKey != "" {
				if err == nil || !strings.Contains(strings.ToLower(err.Error()), tc.wantErrKey) {
					t.Errorf("NewNetworkOptions() error = %v, want error naming %q", err, tc.wantErrKey)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewNetworkOptions() error = %v, want nil", err)
			}

			g := *want.GlobalOptions
			g.JobActiveDeadline = tc.jobActiveDeadline
			want.GlobalOptions = &g
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("NewNetworkOptions() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestOptionsSchema(t *testing.T) {
	s := NetworkSuite{}
	actual, err := s.OptionsSchema()
	if err != nil {
		t.Fatalf("OptionsSchema() error = %v, want nil", err)
	}

	want := suites.Options{
		"iperfClientMessageSizeBytes": 1024,
		"iperfClientParallelStreams":  1,
		"iperfIPFamily":               "-4",
		"iperfServerPort":             22865,
		"iperfTestDurationSeconds":    10,
		"netperfIPFamily":             "-4",
		"netperfTestLengthSeconds":    10,
		"netperfTestStartWaitSeconds": 2,
	}
	if diff := cmp.Diff(want, actual); diff != "" {
		t.Errorf("OptionsSchema() mismatch (-want +got):\n%s", diff)
	}
}
