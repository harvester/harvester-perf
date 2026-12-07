package resourcefootprint

import (
	"context"
	"fmt"
	"time"

	"github.com/harvester/hvperf/internal/suites/options"
	"github.com/harvester/hvperf/pkg/k8s"
	pkgprom "github.com/harvester/hvperf/pkg/prometheus"
	"github.com/harvester/hvperf/pkg/suites"
	"k8s.io/klog/v2"
)

const (
	footprintNamespaceFilter = `namespace=~"cattle-capi-system|cattle-fleet-local-system|cattle-fleet-system|cattle-monitoring-system|cattle-system|cattle-turtles-system|fleet-local|harvester-system|kube-system|longhorn-system"`

	// Per-namespace usage.
	queryNsCPU = `sum by (namespace, node) (rate(container_cpu_usage_seconds_total{container!="", pod!="", ` + footprintNamespaceFilter + `}[5m]))`
	queryNsMem = `avg_over_time((sum by (namespace, node) (container_memory_working_set_bytes{container!="", pod!="", ` + footprintNamespaceFilter + `}))[5m:30s])`

	// Per-namespace requests.
	queryRequestCPU = `sum by (namespace, node) (kube_pod_container_resource_requests{resource="cpu", node!="", ` + footprintNamespaceFilter + `})`
	queryRequestMem = `sum by (namespace, node) (kube_pod_container_resource_requests{resource="memory", node!="", ` + footprintNamespaceFilter + `})`

	// Host memory — kernel view.
	queryHostMemTotal     = `node_memory_MemTotal_bytes * on(instance) group_left(nodename) node_uname_info`
	queryHostMemAvailable = `node_memory_MemAvailable_bytes * on(instance) group_left(nodename) node_uname_info`

	// Allocatable.
	queryAllocCPU = `kube_node_status_allocatable{resource="cpu"}`
	queryAllocMem = `kube_node_status_allocatable{resource="memory"}`
)

var _ suites.Suite = &ResourceFootprintSuite{}

func init() {
	suite := &ResourceFootprintSuite{}
	suite.Marshal = suite
	suites.Register(suite)
}

type ResourceFootprintSuite struct {
	suites.SuiteMarshaler
	*suites.Clients
	*suites.ProgressReporter
}

type resourceFootprintOptions struct {
	*options.GlobalOptions `mapstructure:",squash" yaml:"-"`
}

func NewResourceFootprintOptions() (*resourceFootprintOptions, error) {
	opts := &resourceFootprintOptions{
		options.NewGlobalOptions(),
	}
	if err := options.DecodeKey("global", &opts.GlobalOptions); err != nil {
		return nil, err
	}
	return opts, nil
}

func (s *ResourceFootprintSuite) SetProgressReporter(progressReporter *suites.ProgressReporter) {
	s.ProgressReporter = progressReporter
}

func (s *ResourceFootprintSuite) Name() string {
	return "system-footprint"
}

func (s *ResourceFootprintSuite) Description() string {
	return "measure the resource footprint of the cluster"
}
func (s *ResourceFootprintSuite) IsExclusive() bool { return false }

func (s *ResourceFootprintSuite) OptionsSchema() (suites.Options, error) {
	return suites.Options{}, nil
}

func (s *ResourceFootprintSuite) Requirements() []suites.Requirement {
	return []suites.Requirement{
		suites.RequirementHardMonitoringAddOnEnabled,
	}
}

func (s *ResourceFootprintSuite) SetClients(clients *suites.Clients) { s.Clients = clients }

func (s *ResourceFootprintSuite) measure(ctx context.Context, queries ...string) *suites.CaseResult {
	metrics := make([]*suites.MetricResult, 0, len(queries))
	start := time.Now()
	for _, query := range queries {
		log := klog.FromContext(ctx).WithValues("query", query)
		log.V(1).Info("promql query sent")

		samples, warnings, err := pkgprom.RunInstant(ctx, s.PromClient, query)
		metric := &suites.MetricResult{
			Query:    query,
			Samples:  samples,
			Warnings: warnings,
		}
		if err != nil {
			metric.Err = err.Error()
		}
		metrics = append(metrics, metric)
		log.V(1).Info("promql query completed", "samples", len(samples), "warnings", warnings, "error", err)
	}

	return suites.NewCaseResult("", start, time.Now()).WithMetricResults(metrics)
}

func (s *ResourceFootprintSuite) measureNamespaceUsage(ctx context.Context) *suites.CaseResult {
	return s.measure(ctx, queryNsCPU, queryNsMem)
}

func (s *ResourceFootprintSuite) measureNamespaceResourceRequests(ctx context.Context) *suites.CaseResult {
	return s.measure(ctx, queryRequestCPU, queryRequestMem)
}

func (s *ResourceFootprintSuite) measureHostMemory(ctx context.Context) *suites.CaseResult {
	return s.measure(ctx, queryHostMemTotal, queryHostMemAvailable)
}

func (s *ResourceFootprintSuite) measureNodeAllocatable(ctx context.Context) *suites.CaseResult {
	return s.measure(ctx, queryAllocCPU, queryAllocMem)
}

func (s *ResourceFootprintSuite) RunE(ctx context.Context, runID, _ string) suites.SuiteResult {
	log := klog.FromContext(ctx)
	cases := []struct {
		name    string
		measure func(ctx context.Context) *suites.CaseResult
	}{
		{
			name:    "per-namespace resource usage",
			measure: func(ctx context.Context) *suites.CaseResult { return s.measureNamespaceUsage(ctx) },
		},
		{
			name:    "per-namespace resource requests",
			measure: func(ctx context.Context) *suites.CaseResult { return s.measureNamespaceResourceRequests(ctx) },
		},
		{
			name:    "host memory",
			measure: func(ctx context.Context) *suites.CaseResult { return s.measureHostMemory(ctx) },
		},
		{
			name:    "node allocatable resources",
			measure: func(ctx context.Context) *suites.CaseResult { return s.measureNodeAllocatable(ctx) },
		},
	}

	monitoringOpts, err := NewResourceFootprintOptions()
	if err != nil {
		return suites.NewSuiteResult(s.Name(), runID).WithError(fmt.Errorf("failed to parse options: %w", err))
	}
	log.V(1).Info("test suite options", "options", monitoringOpts)

	enabled, err := k8s.MonitoringEnabled(ctx, s.Clients, monitoringOpts.MonitoringNamespace, monitoringOpts.MonitoringAddonName)
	if err != nil {
		return suites.NewSuiteResult(s.Name(), runID).WithError(fmt.Errorf("failed to check if monitoring is enabled: %w", err))
	}
	if !enabled {
		return suites.NewSuiteResult(s.Name(), runID).WithError(fmt.Errorf("monitoring add-on %s not enabled in namespace %s", monitoringOpts.MonitoringAddonName, monitoringOpts.MonitoringNamespace))
	}
	log.V(1).Info("monitoring add-on is enabled", "addonName", monitoringOpts.MonitoringAddonName, "namespace", monitoringOpts.MonitoringNamespace)

	results := make([]*suites.CaseResult, 0, len(cases))
	for _, c := range cases {
		cctx := klog.NewContext(ctx, log.WithValues("caseName", c.name))
		s.CaseStart(cctx, s.Name(), c.name)
		caseResult := c.measure(cctx)
		caseResult.CaseName = c.name
		results = append(results, caseResult)
		s.CaseDone(cctx, s.Name(), c.name, caseResult.State, time.Since(caseResult.DateTimeStart))
	}

	return suites.NewSuiteResult(s.Name(), runID).WithResults(results)
}
