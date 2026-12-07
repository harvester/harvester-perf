package nodes

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/harvester/hvperf/internal/suites/options"
	"github.com/harvester/hvperf/pkg/k8s"
	"github.com/harvester/hvperf/pkg/suites"
	"github.com/spf13/viper"
	"go.yaml.in/yaml/v4"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/klog/v2"
)

var _ suites.Suite = &NodeCapacitySuite{}

func init() {
	suites.Register(NewNodeCapacitySuite())
}

// NodeCapacitySuite implements test suite to assess node resource capacity.
type NodeCapacitySuite struct {
	suites.SuiteMarshaler
	*suites.ProgressReporter
	*suites.Clients
}

// NewNodeCapacitySuite creates a new instance of NodeCapacitySuite.
func NewNodeCapacitySuite() *NodeCapacitySuite {
	s := &NodeCapacitySuite{}
	s.Marshal = s
	return s
}

func (s *NodeCapacitySuite) Name() string {
	return "node-capacity"
}

func (s *NodeCapacitySuite) Description() string {
	return "assess the node resource capacity of the cluster"
}

func (s *NodeCapacitySuite) IsExclusive() bool {
	return false
}

func (s *NodeCapacitySuite) RunE(ctx context.Context, runID, namespace string) suites.SuiteResult {
	log := klog.FromContext(ctx)
	cases := []struct {
		caseName string
		caseFunc func(context.Context, string) *suites.CaseResult
	}{
		{
			caseName: "node os info",
			caseFunc: func(ctx context.Context, caseName string) *suites.CaseResult {
				return s.execNodeOSInfo(ctx, caseName)
			},
		},
		{
			caseName: "node disk info",
			caseFunc: func(ctx context.Context, caseName string) *suites.CaseResult {
				o, err := NewCapacityOptions(s.Name())
				if err != nil {
					return suites.NewCaseResult(caseName, time.Now(), time.Now()).WithError(err)
				}
				log.WithValues("caseName", caseName).V(1).Info("capacity options", "options", o)

				return s.execNodeDiskInfo(
					ctx,
					caseName,
					runID,
					namespace,
					o,
				)
			},
		},
	}

	var caseResults []*suites.CaseResult
	for _, c := range cases {
		cctx := klog.NewContext(ctx, log.WithValues("caseName", c.caseName))
		s.CaseStart(cctx, s.Name(), c.caseName)
		caseResult := c.caseFunc(cctx, c.caseName)
		caseResults = append(caseResults, caseResult)
		s.CaseDone(cctx, s.Name(), c.caseName, caseResult.State, time.Since(caseResult.DateTimeStart))
	}
	return suites.NewSuiteResult(s.Name(), runID).WithResults(caseResults)
}

func (s *NodeCapacitySuite) execNodeOSInfo(ctx context.Context, name string) *suites.CaseResult {
	nodes, err := s.K8sClientSet.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return suites.NewCaseResult(name, time.Now(), time.Now()).WithError(fmt.Errorf("failed to list nodes: %w", err))
	}

	var results []*suites.K8sResourceResult
	start := time.Now()
	for _, node := range nodes.Items {
		log := klog.FromContext(ctx).WithValues("node", node.GetName())
		log.V(1).Info("collecting node resource info")

		result := &suites.K8sResourceResult{
			Resource: "node",
			Subject:  node.GetName(),
			Data:     map[string]string{},
		}

		pods, err := s.K8sClientSet.CoreV1().Pods("").List(ctx, metav1.ListOptions{
			FieldSelector: "spec.nodeName=" + node.GetName() + ",status.phase=Running",
		})
		if err != nil {
			result.Err = err.Error()
			results = append(results, result)
			continue
		}

		status := node.Status
		nodeInfo := status.NodeInfo
		result.Data["architecture"] = nodeInfo.Architecture
		result.Data["container.runtime"] = nodeInfo.ContainerRuntimeVersion
		result.Data["cpu.allocatable"] = status.Allocatable.Cpu().String()
		result.Data["cpu.capacity"] = status.Capacity.Cpu().String()
		result.Data["ephemeral-storage.allocatable"] = status.Allocatable.StorageEphemeral().String()
		result.Data["ephemeral-storage.capacity"] = status.Capacity.StorageEphemeral().String()
		result.Data["kernel.version"] = nodeInfo.KernelVersion
		result.Data["kubelet.version"] = nodeInfo.KubeletVersion
		result.Data["memory.allocatable"] = status.Allocatable.Memory().String()
		result.Data["memory.capacity"] = status.Capacity.Memory().String()
		result.Data["os.image"] = nodeInfo.OSImage
		result.Data["pods.capacity"] = status.Capacity.Pods().String()
		result.Data["pods.running"] = strconv.Itoa(len(pods.Items))

		results = append(results, result)
	}

	caseResult := suites.NewCaseResult(name, start, time.Now())
	caseResult = caseResult.WithK8sResourceResults(results)
	return caseResult
}

func (s *NodeCapacitySuite) execNodeDiskInfo(
	ctx context.Context,
	caseName string,
	runID string,
	namespace string,
	opts *CapacityOptions,
) *suites.CaseResult {
	if _, err := k8s.EnsureNamespace(ctx, s.Clients, namespace, runID, opts.NamespaceReadyTimeout); err != nil {
		return suites.NewCaseResult(caseName, time.Now(), time.Now()).WithError(fmt.Errorf("failed to ensure namespace '%s' is ready: %w", namespace, err))
	}

	start := time.Now()
	ds, pods, err := k8s.EnsureDaemonSetReady(
		ctx,
		s.Clients,
		s.Name(),
		runID,
		namespace,
		opts.JobPodImageName+":"+opts.JobPodImageTag,
		opts.JobActiveDeadline,
		opts.JobPodReadyTimeout,
	)
	if err != nil {
		return suites.NewCaseResult(caseName, time.Now(), time.Now()).WithError(err)
	}

	var cmdResults []*suites.CmdResult
	cmd := []string{"nsenter", "--target", "1", "--mount", "--", "lsblk", "-o", "NAME,KNAME,SIZE,FSTYPE,LABEL,MOUNTPOINTS,TYPE,PKNAME,ROTA,MODEL"}
	if opts.LsblkOutputFormat != "" {
		cmd = append(cmd, opts.LsblkOutputFormat)
	}
	cmds := [][]string{cmd}
	for _, pod := range pods {
		log := klog.FromContext(ctx).WithValues("pod", pod.Name, "node", pod.Spec.NodeName)
		for _, cmd := range cmds {
			log.V(1).Info("remote exec sent", "cmd", strings.Join(cmd, " "))
			out, err := k8s.ExecPod(ctx, s.Clients, pod, opts.PrimaryContainerName, cmd)
			cmdResult := suites.NewCmdResult(
				cmd,
				pod.Spec.NodeName,
				out.Stdout,
				out.Stderr,
				err,
			)
			cmdResults = append(cmdResults, cmdResult)
			log.V(1).Info("remote exec completed", "stdout", out.Stdout, "stderr", out.Stderr, "err", err)
		}
	}

	objs := []runtime.Object{ds}
	for _, pod := range pods {
		objs = append(objs, pod)
	}
	return suites.NewCaseResult(caseName, start, time.Now()).
		WithCmdResults(cmdResults).
		WithRuntimeObjects(objs...)
}

func (s *NodeCapacitySuite) OptionsSchema() (suites.Options, error) {
	opts, err := defaultOptions()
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

func (s *NodeCapacitySuite) Requirements() []suites.Requirement {
	return []suites.Requirement{
		suites.RequirementPodExecAllowed,
	}
}

func (s *NodeCapacitySuite) SetClients(clientSets *suites.Clients) {
	s.Clients = clientSets
}

func (s *NodeCapacitySuite) SetProgressReporter(reporter *suites.ProgressReporter) {
	s.ProgressReporter = reporter
}

type CapacityOptions struct {
	*options.GlobalOptions `mapstructure:",squash" yaml:"-" `
	LsblkOutputFormat      string `yaml:"-"`
}

const (
	lsblkOutputFormatDefault = ""
	lsblkOutputFormatJSON    = "-J"
)

func NewCapacityOptions(suiteName string) (*CapacityOptions, error) {
	opts, err := defaultOptions()
	if err != nil {
		return nil, err
	}

	if viper.GetString("outputFormat") == "json" {
		opts.LsblkOutputFormat = lsblkOutputFormatJSON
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

func defaultOptions() (*CapacityOptions, error) {
	return &CapacityOptions{
		GlobalOptions:     options.NewGlobalOptions(),
		LsblkOutputFormat: lsblkOutputFormatDefault,
	}, nil
}
