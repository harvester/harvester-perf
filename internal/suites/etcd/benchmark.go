package etcd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/harvester/hvperf/internal/suites/options"
	"github.com/harvester/hvperf/pkg/k8s"
	prom "github.com/harvester/hvperf/pkg/prometheus"
	"github.com/harvester/hvperf/pkg/suites"
	"github.com/spf13/viper"
	"go.yaml.in/yaml/v4"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/klog/v2"
)

func init() {
	suites.Register(NewBenchmarkSuite())
}

var _ suites.Suite = &BenchmarkSuite{}

// BenchmarkSuite implements test suite to assess etcd performance.
type BenchmarkSuite struct {
	suites.SuiteMarshaler
	*suites.ProgressReporter
	*suites.Clients
}

// NewBenchmarkSuite creates a new instance of EtcdBenchmarkSuite with the
// provided options.
func NewBenchmarkSuite() *BenchmarkSuite {
	s := &BenchmarkSuite{}
	s.Marshal = s
	return s
}

func (s *BenchmarkSuite) Name() string {
	return "etcd-benchmark"
}

func (s *BenchmarkSuite) Description() string {
	return "run the etcd-benchmark tool to against the cluster's etcd"
}

func (s *BenchmarkSuite) IsExclusive() bool {
	return true
}

func (s *BenchmarkSuite) RunE(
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

	o, err := NewBenchmarkOptions(s.Name(), toolsDir, outputFormat)
	if err != nil {
		return suites.NewSuiteResult(s.Name(), runID).WithError(fmt.Errorf("failed to create benchmark options: %w", err))
	}
	log.V(1).Info("test suite options", "options", o)

	etcd, etcdReady, err := k8s.EnsureEtcdReady(ctx, s.Clients, o.EtcdNamespace, o.EtcdReadyTimeout)
	if err != nil {
		return suites.NewSuiteResult(s.Name(), runID).WithError(fmt.Errorf("failed to ensure etcd is ready: %w", err))
	}
	if !etcdReady {
		return suites.NewSuiteResult(s.Name(), runID).WithError(fmt.Errorf("etcd is not ready after %v", o.EtcdReadyTimeout))
	}
	log.V(1).Info("etcd ready", "namespace", o.EtcdNamespace, "etcdCount", len(etcd.Items))

	if _, err := k8s.EnsureNamespace(ctx, s.Clients, namespace, runID, o.NamespaceReadyTimeout); err != nil {
		return suites.NewSuiteResult(s.Name(), runID).WithError(fmt.Errorf("failed to ensure namespace is ready: %w", err))
	}
	log.V(1).Info("test namespace ready", "namespace", namespace)

	// list of case results to be reported in the suite result
	var caseResults []*suites.CaseResult

	// check if monitoring addon is enabled and ready. if not, mark the monitoring
	// test case as 'skipped'.
	monitoringAvailable := true
	monCaseName := "etcd monitoring (promql)"
	var monErr error
	if err := s.monitoring(ctx, runID, namespace, len(etcd.Items), o); err != nil {
		monErr = err
		monitoringAvailable = false
	}

	// ensure the job is created and ready
	overrides := func(job *batchv1.Job) error {
		envVar := corev1.EnvVar{
			Name:  "ARTIFACTS",
			Value: "/artifacts",
		}
		job.Spec.Template.Spec.Containers[0].Env = append(job.Spec.Template.Spec.Containers[0].Env, envVar)
		return nil
	}
	job, pod, err := k8s.EnsureJobReady(ctx, s.Clients,
		s.Name(),
		runID,
		namespace,
		o.JobPodNode,
		o.JobPodImageName+":"+o.JobPodImageTag,
		o.JobActiveDeadline,
		o.JobPodReadyTimeout,
		o.JobPodTTLAfterFinished,
		o.JobSuspend,
		overrides)
	if err != nil {
		return suites.NewSuiteResult(s.Name(), runID).WithError(fmt.Errorf("failed to ensure etcd benchmark job is ready: %w", err))
	}
	log.V(1).Info("job ready", "job", job.GetName(), "pod", pod.GetName(), "phase", pod.Status.Phase)

	// copy the etcdctl and benchmark binaries to the job pod. the job pod has a
	// host mount to /var/lib/rancher, where the etcd tls certs are stored.
	log.V(1).Info("remote copy started", "etcdctlPath", o.EtcdctlLocalPath, "benchmarkPath", o.EtcdBenchmarkLocalPath, "pod", pod.GetName())
	if err := k8s.CopyToJobPod(
		ctx,
		s.Clients,
		pod,
		o.PrimaryContainerName,
		o.EtcdRemoteCopyTargetDir,
		o.EtcdctlLocalPath,
		o.EtcdBenchmarkLocalPath,
	); err != nil {
		return suites.NewSuiteResult(s.Name(), runID).WithError(fmt.Errorf("failed to copy tools to pod job %s/%s: %w", pod.GetNamespace(), pod.GetName(), err))
	}

	cases := []struct {
		caseName     string
		caseFn       func(context.Context, string, *corev1.Pod, *BenchmarkOptions, ...string) *suites.CaseResult
		optsOverride func() *BenchmarkOptions
	}{
		{
			caseName:     "etcd healthcheck",
			caseFn:       s.execHealthcheck,
			optsOverride: func() *BenchmarkOptions { return o },
		},
		{
			caseName:     "etcd benchmark (serial)",
			caseFn:       s.execBenchmark,
			optsOverride: func() *BenchmarkOptions { return o },
		},
		{
			caseName: "etcd benchmark (concurrent)",
			caseFn:   s.execBenchmark,
			optsOverride: func() *BenchmarkOptions {
				clone := o.Clone()
				clone.PutLoadSize = DefaultConcurrentLoadSize
				clone.GRPCClientCount = DefaultConcurrentClientCount
				clone.GRPCConnCount = DefaultConcurrentConnCount
				return clone
			},
		},
		{
			caseName:     "etcd check perf",
			caseFn:       s.execCheckPerf,
			optsOverride: func() *BenchmarkOptions { return o },
		},
	}

	benchmarkStart := time.Now()
	for _, c := range cases {
		cctx := klog.NewContext(ctx, log.WithValues("caseName", c.caseName))
		s.CaseStart(cctx, s.Name(), c.caseName)
		optsOverride := c.optsOverride()
		caseResult := c.caseFn(cctx, c.caseName, pod, optsOverride, s.args(optsOverride)...)
		caseResults = append(caseResults, caseResult)
		s.CaseDone(cctx, s.Name(), c.caseName, caseResult.State, time.Since(caseResult.DateTimeStart))
	}

	// monitoring add-on is enabled and ready, wait for the prometheus job to be
	// ready for scrape interval before executing promql queries
	if monitoringAvailable {
		log.V(1).Info("monitoring add-on is enabled and ready", "addonName", o.MonitoringAddonName, "namespace", o.MonitoringNamespace)
		caseName := monCaseName
		cctx := klog.NewContext(ctx, log.WithValues("caseName", caseName))

		s.CaseStart(cctx, s.Name(), caseName)
		caseResult := s.execPromQL(cctx, caseName, o, pod, time.Since(benchmarkStart))
		caseResults = append(caseResults, caseResult)
		s.CaseDone(cctx, s.Name(), caseName, caseResult.State, time.Since(caseResult.DateTimeStart))
	} else {
		caseResults = append(caseResults, suites.NewCaseResult(monCaseName, time.Now(), time.Now()).WithSkipped(monErr))
	}

	suiteParams, err := suites.ToSuiteParams(o)
	if err != nil {
		// just log the params conversion error, don't fail the suite. the only effect
		// is that the suite params won't be reported in the results.
		log.V(1).Error(err, "failed to convert suite options to suite params")
	}

	return suites.NewSuiteResult(s.Name(), runID).WithParams(suiteParams).WithResults(caseResults)
}

func (s *BenchmarkSuite) args(opts *BenchmarkOptions) []string {
	endpointsArgs := []string{
		"--endpoints", opts.EtcdEndpoints,
	}
	tlsArgs := []string{
		"--cacert", fmt.Sprintf("%s/server-ca.crt", opts.EtcdRemoteTLSCertDir),
		"--cert", fmt.Sprintf("%s/server-client.crt", opts.EtcdRemoteTLSCertDir),
		"--key", fmt.Sprintf("%s/server-client.key", opts.EtcdRemoteTLSCertDir),
	}
	return append(endpointsArgs, tlsArgs...)
}

func (s *BenchmarkSuite) execHealthcheck(
	ctx context.Context,
	name string,
	pod *corev1.Pod,
	opts *BenchmarkOptions,
	args ...string,
) *suites.CaseResult {
	cmds := [][]string{
		{"etcdctl", "endpoint", "status"},
		{"etcdctl", "endpoint", "health"},
		{"etcdctl", "member", "list"},
	}
	outArgs := []string{
		"-w", opts.EtcdctlOutputFormat,
	}

	var cmdResults []*suites.CmdResult
	start := time.Now()
	for _, cmd := range cmds {
		cmd = append(cmd, outArgs...)
		cmd = append(cmd, args...)
		out, err := k8s.ExecPod(ctx, s.Clients, pod, opts.PrimaryContainerName, cmd)
		cmdResult := suites.NewCmdResult(cmd, pod.Spec.NodeName, out.Stdout, out.Stderr, err)
		cmdResults = append(cmdResults, cmdResult)
	}
	return suites.NewCaseResult(name, start, time.Now()).
		WithCmdResults(cmdResults).
		WithRuntimeObjects(pod)
}

func (s *BenchmarkSuite) execCheckPerf(
	ctx context.Context,
	name string,
	pod *corev1.Pod,
	opts *BenchmarkOptions,
	args ...string,
) *suites.CaseResult {
	outArgs := []string{
		"-w", opts.EtcdctlOutputFormat,
		"--load", opts.CheckPerfLoadSize,
	}
	cmds := [][]string{
		{"etcdctl", "check", "perf"},
	}

	var cmdResults []*suites.CmdResult
	start := time.Now()
	args = append(args, outArgs...)
	for _, cmd := range cmds {
		cmd = append(cmd, args...)
		out, errExec := k8s.ExecPod(ctx, s.Clients, pod, opts.PrimaryContainerName, cmd)
		cmdResult := suites.NewCmdResult(cmd, pod.Spec.NodeName, out.Stdout, "", errExec)
		cmdResults = append(cmdResults, cmdResult)

		// 'check perf' returns very verbose stderr output. instead of cramming it into
		// the result, we save it to a temp file.
		if out.Stderr != "" {
			writeToTemp(ctx, out.Stderr, name)
		}
	}

	return suites.NewCaseResult(name, start, time.Now()).
		WithCmdResults(cmdResults).
		WithRuntimeObjects(pod)
}

func (s *BenchmarkSuite) execBenchmark(
	ctx context.Context,
	name string,
	pod *corev1.Pod,
	opts *BenchmarkOptions,
	args ...string,
) *suites.CaseResult {
	cmds := [][]string{
		{
			// write serial
			"benchmark",
			"--conns", fmt.Sprintf("%v", opts.GRPCConnCount),
			"--clients", fmt.Sprintf("%v", opts.GRPCClientCount),
			"put",
			"--key-size", fmt.Sprintf("%v", opts.PutKeySize),
			"--sequential-keys",
			"--total", fmt.Sprintf("%v", opts.PutLoadSize),
			"--val-size", fmt.Sprintf("%v", opts.PutValSize),
		},
		{
			// read linearizable
			"benchmark",
			"--conns", fmt.Sprintf("%v", opts.GRPCConnCount),
			"--clients", fmt.Sprintf("%v", opts.GRPCClientCount),
			"range",
			"hvperf-probe",
			"--consistency", DefaultRangeConsistencyLinearizable,
			"--total", fmt.Sprintf("%v", opts.PutLoadSize),
		},
		{
			// read serializable
			"benchmark",
			"--conns", fmt.Sprintf("%v", opts.GRPCConnCount),
			"--clients", fmt.Sprintf("%v", opts.GRPCClientCount),
			"range",
			"hvperf-probe",
			"--consistency", DefaultRangeConsistencySerializable,
			"--total", fmt.Sprintf("%v", opts.PutLoadSize),
		},
	}

	var cmdResults []*suites.CmdResult
	start := time.Now()
	for _, cmd := range cmds {
		cmd = append(cmd, args...)
		if opts.EtcdBenchmarkOutputFormat == "--report-perfdash" {
			// remove any existing json files in the /artifacts folder from the previous
			// benchmark run before starting the next run. this ensures that we only have
			// the latest benchmark results in the /artifacts folder.
			cmd = append(cmd, opts.EtcdBenchmarkOutputFormat)
			cmd = []string{
				"/bin/bash",
				"-c",
				fmt.Sprintf("rm -f /artifacts/*.json && %s", strings.Join(cmd, " ")),
			}
		}

		var cmdResult *suites.CmdResult
		outExec, errExec := k8s.ExecPod(ctx, s.Clients, pod, opts.PrimaryContainerName, cmd)
		cmdResult = suites.NewCmdResult(cmd, pod.Spec.NodeName, outExec.Stdout, "", errExec)

		// the benchmark tool usually returns very verbose stderr output. instead of
		// cramming it into the result, we save it to a temp file.
		if outExec.Stderr != "" {
			writeToTemp(ctx, outExec.Stderr, name)
		}

		// if benchmark completed with no errors and the output format is set to
		// report-perfdash, then we cat the json result file in the container's
		// /artifacts folder.
		// in this output format, we only want json content so we can discard the
		// stdout and stderr of the original benchmark command.
		if errExec == nil && opts.EtcdBenchmarkOutputFormat == "--report-perfdash" {
			cmdFind := []string{
				"/bin/bash",
				"-c",
				"find /artifacts/ -type f -name '*.json' -exec cat {} +",
			}
			outFind, errFind := k8s.ExecPod(ctx, s.Clients, pod, opts.PrimaryContainerName, cmdFind)
			if errFind == nil && strings.TrimSpace(outFind.Stdout) == "" {
				errFind = errors.New("no perfdash json files found in /artifacts")
			}
			cmdResult = suites.NewCmdResult(cmd, pod.Spec.NodeName, outFind.Stdout, outFind.Stderr, errFind)
		}
		cmdResults = append(cmdResults, cmdResult)
	}

	return suites.NewCaseResult(name, start, time.Now()).
		WithCmdResults(cmdResults).
		WithRuntimeObjects(pod)
}

func (s *BenchmarkSuite) monitoring(
	ctx context.Context,
	runID string,
	namespace string,
	etcdCount int,
	opts *BenchmarkOptions,
) error {
	ready, err := k8s.MonitoringEnabled(ctx, s.Clients, opts.MonitoringNamespace, opts.MonitoringAddonName)
	if err != nil {
		return fmt.Errorf("failed to check if monitoring addon is enabled, skipping promql execution: %w", err)
	}

	// skip if not ready
	if !ready {
		return fmt.Errorf("monitoring add-on is not ready, skipping promql execution")
	}

	// etcd metrics are not exposed by default, so we need to ensure that the pod
	// monitor is created
	podMonOpts := &k8s.PodMonitorOption{
		Name:            s.Name(),
		Namespace:       namespace,
		EndpointScheme:  opts.EtcdMetricsScheme,
		EtcdCount:       etcdCount,
		LabelSelector:   k8s.EtcdLabelSelector.MatchLabels,
		MetricsPortName: opts.EtcdMetricsPortName,
		MetricsPath:     opts.EtcdMetricsPath,
		ScrapeInterval:  opts.MonitoringPodMonitorScrapeInterval,
		TargetNamespace: opts.EtcdNamespace,
		WaitTimeout:     opts.MonitoringWaitPodMonitorTimeout,
	}
	_, err = k8s.EnsurePodMonitor(
		ctx,
		s.Clients,
		s.Name(),
		runID,
		podMonOpts,
	)
	return err
}

func (s *BenchmarkSuite) execPromQL(
	ctx context.Context,
	caseName string,
	opts *BenchmarkOptions,
	pod *corev1.Pod,
	benchmarkDuration time.Duration,
) *suites.CaseResult {
	rangeDuration := benchmarkDuration + opts.MonitoringPodMonitorScrapeInterval
	rangeDuration = rangeDuration.Truncate(time.Second) + time.Second

	queries := []string{
		// p99 WAL fsync
		fmt.Sprintf(`histogram_quantile(0.99,sum by (le, pod) (rate(etcd_disk_wal_fsync_duration_seconds_bucket{namespace='%s'}[%s])))`, opts.EtcdNamespace, rangeDuration),

		// p99 backend commit
		fmt.Sprintf(`histogram_quantile(0.99,sum by (le, pod) (rate(etcd_disk_backend_commit_duration_seconds_bucket{namespace='%s'}[%s])))`, opts.EtcdNamespace, rangeDuration),

		// rate of WAL write bytes
		fmt.Sprintf(`sum by (pod) (rate(etcd_disk_wal_write_bytes_total{namespace='%s'}[%s]))`, opts.EtcdNamespace, rangeDuration),

		// p99 peer round-trip time
		// query for ROUND_TRIPPER_RAFT_MESSAGE connection type to fetch small
		// heartbeat/consensus traffic which dictates election-timeout risk
		fmt.Sprintf(`histogram_quantile(0.99,sum by (le, pod, To) (rate(etcd_network_peer_round_trip_time_seconds_bucket{namespace='%s', ConnectionType='ROUND_TRIPPER_RAFT_MESSAGE'}[%s])))`, opts.EtcdNamespace, rangeDuration),

		// peer send failure rates for multi-node cluster
		// use the 'To' group-by to obtain the per peer node rates, instead of the
		// cluster-wide rate
		fmt.Sprintf(`sum by (pod, To) (rate(etcd_network_peer_sent_failures_total{namespace="%s"}[%s]))`, opts.EtcdNamespace, rangeDuration),

		// peer receive failure rates for multi-node cluster
		// use the 'From' group-by to obtain the per peer node rates, instead of the
		// cluster-wide rate
		fmt.Sprintf(`sum by (pod, From) (rate(etcd_network_peer_received_failures_total{namespace="%s"}[%s]))`, opts.EtcdNamespace, rangeDuration),
	}

	var metricResults []*suites.MetricResult
	start := time.Now()
	for _, query := range queries {
		v, _, err := prom.RunInstant(ctx, s.PromClient, query)
		result := &suites.MetricResult{
			Query:   query,
			Samples: v,
		}
		if err != nil {
			result.Err = err.Error()
		}
		metricResults = append(metricResults, result)
	}
	return suites.NewCaseResult(caseName, start, time.Now()).
		WithMetricResults(metricResults).
		WithRuntimeObjects(pod)
}

// writeToTemp writes the given content to a temporary file and logs the path.
// all errors are logged but not returned, since this is a best-effort operation
// and should not fail the benchmark suite.
func writeToTemp(ctx context.Context, content string, caseName string) {
	log := klog.FromContext(ctx)
	timestamp := time.Now().Format("20060102-150405")
	prefix := strings.ReplaceAll(caseName, " ", "-")
	tmpFile, err := os.CreateTemp("", fmt.Sprintf("%s-%s-stderr-*.log", prefix, timestamp))
	defer func() {
		if tmpFile != nil {
			//nolint:errcheck
			tmpFile.Close()
		}
	}()
	if err != nil {
		log.V(1).Error(err, "failed to create temp file for benchmark stderr output")
		return
	}

	if _, err := tmpFile.WriteString(content); err != nil {
		log.V(1).Error(err, "failed to write benchmark stderr output to temp file")
		return
	}

	absPath, err := filepath.Abs(tmpFile.Name())
	if err != nil {
		log.V(1).Error(err, "failed to get absolute path of temp file for benchmark stderr output")
		return
	}
	log.V(1).Info("saved benchmark stderr output to temp file", "path", absPath)
}

func (s *BenchmarkSuite) OptionsSchema() (suites.Options, error) {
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

func (s *BenchmarkSuite) Requirements() []suites.Requirement {
	return []suites.Requirement{
		suites.RequirementEtcdReady,
		suites.RequirementSoftMonitoringAddOnEnabled,
		suites.RequirementPodExecAllowed,
		suites.RequirementRKE2EtcdMetricsEnabled,
	}
}

func (s *BenchmarkSuite) SetClients(clients *suites.Clients) {
	s.Clients = clients
}

func (s *BenchmarkSuite) SetProgressReporter(progressReporter *suites.ProgressReporter) {
	s.ProgressReporter = progressReporter
}

type BenchmarkOptions struct {
	*options.GlobalOptions `mapstructure:",squash" yaml:"-"`

	EtcdBenchmarkLocalPath    string `yaml:"-"`
	EtcdBenchmarkOutputFormat string `yaml:"-"`
	EtcdctlLocalPath          string `yaml:"-"`
	EtcdctlOutputFormat       string `yaml:"-"`
	EtcdEndpoints             string `yaml:"etcdEndpoints"`
	EtcdMetricsPath           string `yaml:"etcdMetricsPath"`
	EtcdMetricsPortName       string `yaml:"etcdMetricsPortName"`
	EtcdMetricsScheme         string `yaml:"etcdMetricsScheme"`
	EtcdRemoteCopyTargetDir   string `yaml:"-"`
	EtcdRemoteTLSCertDir      string `yaml:"-"`
	CheckPerfLoadSize         string `yaml:"checkPerfLoadSize"`
	PutLoadSize               uint64 `yaml:"putLoadSize"`
	PutKeySize                uint64 `yaml:"putKeySize"`
	PutValSize                uint64 `yaml:"putValSize"`
	GRPCConnCount             uint64 `yaml:"grpcConnCount"`
	GRPCClientCount           uint64 `yaml:"grpcClientCount"`
}

const (
	etcdctlOutputFormatDefault        = "simple"
	etcdctlOutputFormatJSON           = "json"
	etcdBenchmarkOutputFormatDefault  = ""
	etcdBenchmarkOutputFormatPerfdash = "--report-perfdash"
)

// NewBenchmarkOptions returns the options for the etcd benchmark suite. It
// merges suite-specific options with the default global options.
func NewBenchmarkOptions(suiteName, toolsDir, outputFormat string) (*BenchmarkOptions, error) {
	opts, err := defaultOptions(toolsDir)
	if err != nil {
		return nil, err
	}

	if outputFormat == "json" {
		opts.EtcdctlOutputFormat = etcdctlOutputFormatJSON
		opts.EtcdBenchmarkOutputFormat = etcdBenchmarkOutputFormatPerfdash
	}

	// apply overrides, if any
	if err := options.DecodeKey("global", &opts.GlobalOptions); err != nil {
		return nil, err
	}
	if err := options.DecodeKey(suiteName, &opts); err != nil {
		return nil, err
	}

	return opts, nil
}

func defaultOptions(toolsDir string) (*BenchmarkOptions, error) {
	return &BenchmarkOptions{
		GlobalOptions: options.NewGlobalOptions(),

		EtcdBenchmarkLocalPath:    filepath.Join(toolsDir, "benchmark"),
		EtcdBenchmarkOutputFormat: etcdBenchmarkOutputFormatDefault,
		EtcdctlLocalPath:          filepath.Join(toolsDir, "etcdctl"),
		EtcdctlOutputFormat:       etcdctlOutputFormatDefault,
		EtcdEndpoints:             "https://127.0.0.1:2379",
		EtcdMetricsPath:           "/metrics",
		EtcdMetricsPortName:       "metrics",
		EtcdMetricsScheme:         "http",
		EtcdRemoteCopyTargetDir:   "/usr/local/bin/",
		EtcdRemoteTLSCertDir:      "/host/rancher/rke2/server/tls/etcd",
		CheckPerfLoadSize:         "s",
		PutLoadSize:               10000,
		PutKeySize:                8,
		PutValSize:                256,
		GRPCClientCount:           1,
		GRPCConnCount:             1,
	}, nil
}

// Clone returns a copy of o.
func (o *BenchmarkOptions) Clone() *BenchmarkOptions {
	globalClone := *o.GlobalOptions
	clone := *o
	clone.GlobalOptions = &globalClone
	return &clone
}

const (
	DefaultConcurrentClientCount        = 500
	DefaultConcurrentConnCount          = 100
	DefaultConcurrentLoadSize           = 50000
	DefaultRangeConsistencySerializable = "s"
	DefaultRangeConsistencyLinearizable = "l"
)
