package network

import (
	"context"
	"fmt"
	"net/netip"
	"path/filepath"
	"time"

	"github.com/harvester/hvperf/internal/suites/options"
	"github.com/harvester/hvperf/pkg/k8s"
	"github.com/harvester/hvperf/pkg/suites"
	"github.com/spf13/viper"
	"go.yaml.in/yaml/v4"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/klog/v2"
)

func init() {
	suites.Register(NewNetworkSuite())
}

var _ suites.Suite = &NetworkSuite{}

type NetworkSuite struct {
	suites.SuiteMarshaler
	*suites.ProgressReporter
	*suites.Clients
}

func NewNetworkSuite() *NetworkSuite {
	n := &NetworkSuite{}
	n.Marshal = n
	return n
}

func (s *NetworkSuite) Name() string {
	return "network-benchmark"
}

func (s *NetworkSuite) Description() string {
	return "run netperf and iperf3 to benchmark the in-cluster network latency and throughput"
}

func (s *NetworkSuite) IsExclusive() bool {
	return true
}

func (s *NetworkSuite) OptionsSchema() (suites.Options, error) {
	opts, err := defaultOptions("")
	if err != nil {
		return nil, err
	}

	b, err := yaml.Dump(&opts)
	if err != nil {
		return nil, err
	}

	var schema suites.Options
	if err := yaml.Load(b, &schema); err != nil {
		return nil, err
	}

	return schema, nil
}

func (s *NetworkSuite) Requirements() []suites.Requirement {
	return []suites.Requirement{suites.RequirementPodExecAllowed}
}

func (s *NetworkSuite) SetClients(clients *suites.Clients) {
	s.Clients = clients
}

func (s *NetworkSuite) SetProgressReporter(reporter *suites.ProgressReporter) {
	s.ProgressReporter = reporter
}

func (s *NetworkSuite) RunE(
	ctx context.Context,
	runID string,
	namespace string,
) suites.SuiteResult {
	log := klog.FromContext(ctx)

	toolsDir := viper.GetString("toolsDir")
	if toolsDir == "" {
		return suites.NewSuiteResult(s.Name(), runID).
			WithError(fmt.Errorf("failed to run test suite - toolsDir is not set"))
	}
	outputFormat := viper.GetString("outputFormat")

	o, err := NewNetworkOptions(s.Name(), toolsDir, outputFormat)
	if err != nil {
		return suites.NewSuiteResult(s.Name(), runID).WithError(err)
	}
	log.V(1).Info("test suite options", "options", o)

	if _, err := k8s.EnsureNamespace(ctx, s.Clients, namespace, runID, o.NamespaceReadyTimeout); err != nil {
		return suites.SuiteResult{
			Name:  s.Name(),
			RunID: runID,
			Err:   fmt.Sprintf("namespace %s not ready: %v", namespace, err.Error()),
		}
	}
	log.V(1).Info("test namespace ready", "namespace", namespace)

	testSuites := []struct {
		name    string
		profile ProfileName
		fn      BenchmarkFunc
	}{
		{
			name:    "netperf",
			profile: ProfileTCPStream,
			fn:      s.netperf,
		},
		{
			name:    "netperf",
			profile: ProfileTCPCRR,
			fn:      s.netperf,
		},
		{
			name:    "netperf",
			profile: ProfileTCPRR,
			fn:      s.netperf,
		},
		{
			name:    "netperf",
			profile: ProfileUDPStream,
			fn:      s.netperf,
		},
		{
			name:    "netperf",
			profile: ProfileUDPRR,
			fn:      s.netperf,
		},
		{
			name:    "iperf3",
			profile: ProfileTCPStream,
			fn:      s.iperf3,
		},
		{
			name:    "iperf3",
			profile: ProfileUDPStream,
			fn:      s.iperf3,
		},
	}

	caseResults := []*suites.CaseResult{}
	for _, testCase := range testSuites {
		tcName := fmt.Sprintf("%s %s", testCase.name, testCase.profile)
		cctx := klog.NewContext(ctx, log.WithValues("caseName", tcName))
		s.CaseStart(cctx, s.Name(), tcName)
		caseResult := testCase.fn(cctx, tcName, runID, namespace, testCase.profile, o)
		caseResults = append(caseResults, caseResult)
		s.CaseDone(cctx, s.Name(), tcName, caseResult.State, time.Since(caseResult.DateTimeStart))
	}

	suiteParams, err := suites.ToSuiteParams(o)
	if err != nil {
		// just log the params conversion error, don't fail the suite. the only effect
		// is that the suite params won't be reported in the results.
		log.V(1).Error(err, "failed to convert suite options to suite params")
	}

	return suites.NewSuiteResult(s.Name(), runID).WithParams(suiteParams).WithResults(caseResults)
}

type NetworkOptions struct {
	*options.GlobalOptions `mapstructure:",squash" yaml:"-"`

	IPerfBinLocalPath           string         `yaml:"-"`
	IPerfClientMessageSizeBytes int            `yaml:"iperfClientMessageSizeBytes"`
	IPerfClientParallelStreams  int            `yaml:"iperfClientParallelStreams"`
	IPerfIPFamily               IPFamilyOption `yaml:"iperfIPFamily"`
	IPerfOutputFormat           string         `yaml:"-"`
	IPerfRemoteCopyTargetDir    string         `yaml:"-"`
	IPerfServerPort             int            `yaml:"iperfServerPort"`
	IPerfTestDurationSeconds    int            `yaml:"iperfTestDurationSeconds"`

	NetPerfIPFamily             IPFamilyOption `yaml:"netperfIPFamily"`
	NetPerfClientLocalPath      string         `yaml:"-"`
	NetPerfOutputFormat         string         `yaml:"-"`
	NetPerfServerLocalPath      string         `yaml:"-"`
	NetPerfRemoteCopyTargetDir  string         `yaml:"-"`
	NetPerfTestLengthSeconds    int            `yaml:"netperfTestLengthSeconds"`
	NetPerfTestStartWaitSeconds int            `yaml:"netperfTestStartWaitSeconds"`
}

const (
	iperfOutputFormatDefault   = ""
	iperfOutputFormatJSON      = "-J"
	netPerfOutputFormatDefault = "-O"
	netPerfOutputFormatKV      = "-k"
)

func NewNetworkOptions(suiteName, toolsDir, outputFormat string) (*NetworkOptions, error) {
	opts, err := defaultOptions(toolsDir)
	if err != nil {
		return nil, err
	}

	if outputFormat == "json" {
		opts.IPerfOutputFormat = iperfOutputFormatJSON
		opts.NetPerfOutputFormat = netPerfOutputFormatKV
	}

	// apply overrides in viper
	if err := options.DecodeKey("global", &opts.GlobalOptions); err != nil {
		return nil, err
	}
	if err := options.DecodeKey(suiteName, &opts); err != nil {
		return nil, err
	}

	return opts, nil
}

func defaultOptions(toolsDir string) (*NetworkOptions, error) {
	return &NetworkOptions{
		GlobalOptions:               options.NewGlobalOptions(),
		IPerfBinLocalPath:           filepath.Join(toolsDir, "iperf3"),
		IPerfClientMessageSizeBytes: 1024,
		IPerfClientParallelStreams:  1,
		IPerfIPFamily:               IPv4,
		IPerfOutputFormat:           iperfOutputFormatDefault,
		IPerfRemoteCopyTargetDir:    "/usr/local/bin/",
		IPerfServerPort:             22865,
		IPerfTestDurationSeconds:    10,

		NetPerfIPFamily:             IPv4,
		NetPerfClientLocalPath:      filepath.Join(toolsDir, "netperf"),
		NetPerfOutputFormat:         netPerfOutputFormatDefault,
		NetPerfServerLocalPath:      filepath.Join(toolsDir, "netserver"),
		NetPerfRemoteCopyTargetDir:  "/usr/local/bin/",
		NetPerfTestLengthSeconds:    10,
		NetPerfTestStartWaitSeconds: 2,
	}, nil
}

func podIPByIPFamily(pod *corev1.Pod, ipFamily IPFamilyOption) (string, error) {
	var serverIP string
LOOP:
	for _, ip := range pod.Status.PodIPs {
		addr, err := netip.ParseAddr(ip.IP)
		if err != nil {
			return "", fmt.Errorf("failed to parse server pod IP '%s': %w", ip.IP, err)
		}

		switch {
		case ipFamily == IPv4 && addr.Is4():
			serverIP = ip.IP
			break LOOP
		case ipFamily == IPv6 && addr.Is6():
			serverIP = ip.IP
			break LOOP
		}
	}

	if serverIP == "" {
		return "", fmt.Errorf("no server pod IP found for requested IP family '%s'", ipFamily)
	}

	return serverIP, nil
}

type (
	BenchmarkFunc         func(context.Context, string, string, string, ProfileName, *NetworkOptions) *suites.CaseResult
	BenchmarkWorkloadType string

	// IPFamilyOption corresponds to the -4 or -6 option in netperf, which specifies
	// whether to use IPv4 or IPv6.
	IPFamilyOption string

	// ProfileName is the name of a netperf test profiles as defined in
	// https://hewlettpackard.github.io/netperf/doc/netperf.html#Options-common-to-TCP-UDP-and-SCTP-tests
	ProfileName string
)

const (
	BenchmarkClient BenchmarkWorkloadType = "client"
	BenchmarkServer BenchmarkWorkloadType = "server"

	IPv4 IPFamilyOption = "-4"
	IPv6 IPFamilyOption = "-6"

	ProfileTCPCRR    ProfileName = "TCP_CRR"
	ProfileTCPRR     ProfileName = "TCP_RR"
	ProfileTCPStream ProfileName = "TCP_STREAM"
	ProfileUDPRR     ProfileName = "UDP_RR"
	ProfileUDPStream ProfileName = "UDP_STREAM"
)
