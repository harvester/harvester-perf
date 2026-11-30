package suites

import (
	"context"

	monclient "github.com/prometheus-operator/prometheus-operator/pkg/client/versioned"
	promv1 "github.com/prometheus/client_golang/api/prometheus/v1"
	dynclient "k8s.io/client-go/dynamic"
	k8sclient "k8s.io/client-go/kubernetes"

	"k8s.io/client-go/rest"
)

// Suite defines the interface that every test suite must implement.
type Suite interface {
	Name() string
	Description() string
	IsExclusive() bool
	RunE(ctx context.Context, runID, namespace string, opt Options) SuiteResult
	OptionsSchema() Options
	Requirements() []Requirement
	SetClients(clients *Clients)
	SetProgressReporter(reporter *ProgressReporter)
}

// Clients holds the K8s API client sets that are used by the test suites
// to interact with the cluster.
type Clients struct {
	K8sClientSet k8sclient.Interface
	DynClientSet dynclient.Interface
	MonClientSet monclient.Interface
	PromClient   promv1.API
	RestConfig   *rest.Config
}

// NewClients creates a new ClientSets with the provided K8s client set.
func NewClients(
	k8sClientSet k8sclient.Interface,
	dynClientSet dynclient.Interface,
	monClientSet monclient.Interface,
	promClient promv1.API,
	restConfig *rest.Config,
) *Clients {
	return &Clients{
		K8sClientSet: k8sClientSet,
		DynClientSet: dynClientSet,
		MonClientSet: monClientSet,
		PromClient:   promClient,
		RestConfig:   restConfig,
	}
}

// WithClients creates a new Suite with the provided Clients.
func WithClients(suite Suite, clients *Clients) Suite {
	suite.SetClients(clients)
	return suite
}

// WithProgressReporter creates a new Suite with the provided ProgressReporter.
func WithProgressReporter(suite Suite, progress *ProgressReporter) Suite {
	suite.SetProgressReporter(progress)
	return suite
}

// Requirement defines a requirement that must be met for a test suite to run. It
// includes a description of the requirement and a policy for how to handle
// missing requirements.
type Requirement struct {
	Name          string                   `json:"name" yaml:"name"`
	Description   string                   `json:"description,omitempty" yaml:"description,omitempty"`
	MissingPolicy RequirementMissingPolicy `json:"missingPolicy,omitempty" yaml:"missingPolicy,omitempty"`
}

var (
	RequirementEtcdReady = Requirement{
		Name:          "etcd-ready",
		Description:   "etcd cluster must be ready",
		MissingPolicy: RequirementMissingPolicyFail,
	}

	RequirementKBenchPodMinCPU = Requirement{
		Name:          "kbench-pod-min-4-cpus",
		Description:   "kbench pod must have at least 4 CPUs",
		MissingPolicy: RequirementMissingPolicyFail,
	}

	RequirementHardMonitoringAddOnEnabled = Requirement{
		Name:          "monitoring-addon-required",
		Description:   "monitoring add-on must be enabled and ready",
		MissingPolicy: RequirementMissingPolicyFail,
	}

	RequirementSoftMonitoringAddOnEnabled = Requirement{
		Name:          "monitoring-addon-optional",
		Description:   "monitoring add-on must be enabled and ready",
		MissingPolicy: RequirementMissingPolicySkip,
	}

	RequirementPodExecAllowed = Requirement{
		Name:          "pod-exec-allowed",
		Description:   "pod exec must be allowed",
		MissingPolicy: RequirementMissingPolicyFail,
	}

	RequirementRKE2EtcdMetricsEnabled = Requirement{
		Name:          "rke2-etcd-metrics-enabled",
		Description:   "rke2 etcd metrics must be enabled",
		MissingPolicy: RequirementMissingPolicySkip,
	}
)

type RequirementMissingPolicy string

const (
	RequirementMissingPolicyFail RequirementMissingPolicy = "fail"
	RequirementMissingPolicySkip RequirementMissingPolicy = "skip"
)
