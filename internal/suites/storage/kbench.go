package storage

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"time"

	"github.com/harvester/hvperf/internal/suites/options"
	"github.com/harvester/hvperf/pkg/k8s"
	prom "github.com/harvester/hvperf/pkg/prometheus"
	"github.com/harvester/hvperf/pkg/suites"
	"github.com/spf13/viper"
	"go.yaml.in/yaml/v4"

	"k8s.io/klog/v2"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

func init() {
	suites.Register(NewKbenchSuite())
}

var (
	_ suites.Suite = &KBenchSuite{}

	// kbenchJSONOutputFiles contains the paths to kbench's JSON output files. their names
	// and paths are hard coded in kbench's run.sh script
	kbenchJSONOutputFiles = []string{
		filepath.Join("/temp", "test_device-read-iops.json"),
		filepath.Join("/temp", "test_device-write-iops.json"),
		filepath.Join("/temp", "test_device-read-bandwidth.json"),
		filepath.Join("/temp", "test_device-write-bandwidth.json"),
		filepath.Join("/temp", "test_device-read-latency.json"),
		filepath.Join("/temp", "test_device-write-latency.json"),
	}
)

type KBenchSuite struct {
	suites.SuiteMarshaler
	*suites.ProgressReporter
	*suites.Clients
}

func NewKbenchSuite() *KBenchSuite {
	k := &KBenchSuite{}
	k.Marshal = k
	return k
}

func (s *KBenchSuite) Name() string {
	return "storage-kbench"
}

func (s *KBenchSuite) Description() string {
	return "run kbench to benchmark the storage performance of the cluster"
}

func (s *KBenchSuite) IsExclusive() bool {
	return true
}

func (s *KBenchSuite) RunE(
	ctx context.Context,
	runID string,
	namespace string,
) suites.SuiteResult {
	log := klog.FromContext(ctx)
	o, err := NewKBenchOptions(s.Name())
	if err != nil {
		return suites.NewSuiteResult(s.Name(), runID).WithError(err)
	}
	log.V(1).Info("test suite options", "options", o)

	if _, err := k8s.EnsureNamespace(ctx, s.Clients, namespace, runID, o.NamespaceReadyTimeout); err != nil {
		return suites.NewSuiteResult(s.Name(), runID).
			WithError(fmt.Errorf("namespace %s not ready: %w", namespace, err))
	}
	log.V(1).Info("test namespace ready", "namespace", namespace)

	var caseResults []*suites.CaseResult
	caseName := "kbench pod pvc"
	cctx := klog.NewContext(ctx, log.WithValues("caseName", caseName))

	s.CaseStart(cctx, s.Name(), caseName)
	caseResult := s.kbenchPodPVC(cctx, caseName, runID, namespace, o)
	caseResults = append(caseResults, caseResult)
	s.CaseDone(cctx, s.Name(), caseName, caseResult.State, time.Since(caseResult.DateTimeStart))

	var (
		nodeName, pvcName string

		// the kbenchJobDuration is used as the promql query range. it's calculated
		// based on the pod start time, which is when kbench starts running. if the pod
		// start time is not available, fall back to the pod creation time, which is
		// when the job was created. this is a conservative estimate of the kbench run
		// duration, but it should be sufficient for our purposes.
		kbenchJobDuration time.Duration
	)
	for _, obj := range caseResult.Objects {
		switch v := obj.(type) {
		case *corev1.Pod:
			nodeName = v.Spec.NodeName
			if st := v.Status.StartTime; st != nil {
				kbenchJobDuration = time.Since(st.Time)
			} else {
				kbenchJobDuration = time.Since(v.CreationTimestamp.Time)
			}
		case *corev1.PersistentVolumeClaim:
			pvcName = v.GetName()
		}
	}
	if nodeName != "" && pvcName != "" {
		caseName = "longhorn monitoring"
		cctx := klog.NewContext(ctx, log.WithValues("caseName", caseName))
		s.CaseStart(cctx, s.Name(), caseName)
		caseResult = s.monitoring(cctx, caseName, namespace, pvcName, kbenchJobDuration, o)
		caseResults = append(caseResults, caseResult)
		s.CaseDone(cctx, s.Name(), caseName, caseResult.State, time.Since(caseResult.DateTimeStart))
	}

	suiteParams, err := suites.ToSuiteParams(o)
	if err != nil {
		// just log the params conversion error, don't fail the suite. the only effect
		// is that the suite params won't be reported in the results.
		log.V(1).Error(err, "failed to convert suite options to suite params")
	}
	return suites.NewSuiteResult(s.Name(), runID).WithParams(suiteParams).WithResults(caseResults)
}

func (s *KBenchSuite) kbenchPodPVC(
	ctx context.Context,
	caseName string,
	runID string,
	namespace string,
	opts *KBenchOptions,
) *suites.CaseResult {
	log := klog.FromContext(ctx)
	start := time.Now()
	pvcStorageSize, err := resource.ParseQuantity(opts.PVCStorageSize)
	if err != nil {
		return suites.NewCaseResult(s.Name(), start, time.Now()).WithError(fmt.Errorf("failed to parse pvc storage size %s: %v", opts.PVCStorageSize, err))
	}

	pvc, err := k8s.CreatePVC(
		ctx,
		s.Clients,
		s.Name(),
		runID,
		namespace,
		opts.PVCStorageClassName,
		pvcStorageSize,
	)
	if err != nil {
		return suites.NewCaseResult(s.Name(), start, time.Now()).WithError(fmt.Errorf("failed to create pvc: %v", err))
	}
	log.V(1).Info("test pvc created", "name", pvc.Name, "namespace", pvc.Namespace, "storageClass", opts.PVCStorageClassName, "size", opts.PVCStorageSize)

	// job spec from https://github.com/longhorn/kbench/blob/main/deploy/fio.yaml
	overrides := func(job *batchv1.Job) error {
		overrideKBenchSpec(runID, job, opts)
		overrideSidecarSpec(job, opts)
		return overrideKBenchPVCMount(job, pvc)
	}

	job, pod, err := k8s.EnsureJobContainerCompleted(
		ctx,
		s.Clients,
		s.Name(),
		runID,
		namespace,
		opts.PrimaryContainerName,
		"", // let k8s pick any node for this pod
		opts.KBenchImageName+":"+opts.KBenchImageTag,
		opts.JobActiveDeadline,
		opts.JobPodReadyTimeout,
		opts.JobPodTTLAfterFinished,
		opts.JobSuspend,
		overrides,
	)
	if err != nil {
		return suites.NewCaseResult(s.Name(), start, time.Now()).WithError(fmt.Errorf("job not completed: %v", err))
	}
	log.V(1).Info("kbench job completed", "name", job.Name, "namespace", job.Namespace, "pod", pod.Name)

	// fetch the latest bound pvc to ensure we have the correct status and volume
	// name. this is unlikely to return an error since the job has completed.
	bound, err := k8s.WaitPVCBound(
		ctx,
		s.Clients,
		pvc,
		opts.PVCBoundTimeout,
	)
	if err != nil {
		return suites.NewCaseResult(s.Name(), start, time.Now()).WithError(fmt.Errorf("pvc not bound: %v", err))
	}

	// if test suite is outputting json, cat the kbench output files from the pod
	if opts.KBenchOutputFormat == "json" {
		var cmdResults []*suites.CmdResult
		for _, remoteFile := range kbenchJSONOutputFiles {
			cmd := []string{"cat", remoteFile}
			out, err := k8s.ExecPod(ctx, s.Clients, pod, opts.SidecarContainerName, cmd)
			cmdResult := suites.NewCmdResult(cmd, pod.Spec.NodeName, out.Stdout, out.Stderr, err)
			cmdResults = append(cmdResults, cmdResult)
		}

		caseResult := suites.NewCaseResult(caseName, start, time.Now()).WithCmdResults(cmdResults).WithRuntimeObjects(job, pod, bound)
		return caseResult
	}

	logOpts := &corev1.PodLogOptions{
		Container: opts.PrimaryContainerName,
	}
	result := &suites.PodLogResult{
		Subject: fmt.Sprintf("%s/%s", pod.GetNamespace(), pod.GetName()),
	}
	logs, err := s.K8sClientSet.CoreV1().Pods(namespace).GetLogs(pod.GetName(), logOpts).Stream(ctx)
	if err != nil {
		result.Err = fmt.Sprintf("failed to get logs for pod %s: %v", pod.GetName(), err)
	}
	if logs != nil {
		//nolint:errcheck
		defer logs.Close()

		b, err := io.ReadAll(logs)
		if err != nil {
			result.Err = fmt.Sprintf("failed to read logs for pod %s: %v", pod.GetName(), err)
		} else {
			result.Logs = string(b)
		}
	}

	caseResult := suites.NewCaseResult(caseName, start, time.Now()).WithRuntimeObjects(job, pod, bound)
	caseResult = caseResult.WithPodLogResults([]*suites.PodLogResult{result})
	return caseResult
}

func (s *KBenchSuite) monitoring(
	ctx context.Context,
	caseName string,
	namespace string,
	pvcName string,
	kbenchRunDuration time.Duration,
	opts *KBenchOptions,
) *suites.CaseResult {
	start := time.Now()
	ready, err := k8s.MonitoringEnabled(ctx, s.Clients, opts.MonitoringNamespace, opts.MonitoringAddonName)
	if err != nil {
		err = fmt.Errorf("failed to check if monitoring addon is enabled, skipping promql execution: %w", err)
		return suites.NewCaseResult(caseName, start, time.Now()).WithSkipped(err)
	}

	// skip if not ready
	if !ready {
		err = fmt.Errorf("monitoring add-on is not ready, skipping promql execution")
		return suites.NewCaseResult(caseName, start, time.Now()).WithSkipped(err)
	}

	results := s.execPromQL(ctx, namespace, pvcName, kbenchRunDuration, opts)
	caseResult := suites.NewCaseResult(caseName, start, time.Now()).WithMetricResults(results)
	return caseResult
}

func (s *KBenchSuite) execPromQL(
	ctx context.Context,
	namespace string,
	pvcName string,
	kbenchRunDuration time.Duration,
	opts *KBenchOptions,
) []*suites.MetricResult {
	queryRange := int(kbenchRunDuration.Seconds())

	// validityCheckQueries are queries that check the validity of the test, such as
	// whether the volume remained. Any non-normal values imply that the test result
	// is invalid.
	// a result of 1 means healthy at every sample during the run; 0 means it was
	// not healthy at least once.
	// the inner min_over_time checks the time series over the query range, assessing
	// if the volume was ever unhealthy during the range window.
	// the outer min handles multiple time series for the same volume (e.g., due to
	// volume movement among nodes). It ensures only the lowest value is returned.
	validityCheckQueries := []string{
		// pvc should remain healthy during the test
		fmt.Sprintf(`min(min_over_time(longhorn_volume_robustness{namespace='%s', pvc='%s', pvc_namespace='%s', state='healthy'}[%ds]))`, opts.LonghornNamespace, pvcName, namespace, queryRange),

		// volume should remain attached
		fmt.Sprintf(`min(min_over_time(longhorn_volume_state{namespace='%s', pvc='%s', pvc_namespace='%s', state='attached'}[%ds]))`, opts.LonghornNamespace, pvcName, namespace, queryRange),
	}

	// overheadQueries are queries that check the resource usage of the instance
	// manager. these overheads happen outside of the kbench pods so they are not
	// captured in the kbench results, but they are important to understand the
	// overall performance of the system.
	overheadQueries := []string{
		fmt.Sprintf(`sum(avg_over_time(longhorn_instance_manager_cpu_usage_millicpu{namespace='%s'}[%ds])) by (node)`, opts.LonghornNamespace, queryRange),
		fmt.Sprintf(`sum(avg_over_time(longhorn_instance_manager_memory_usage_bytes{namespace='%s'}[%ds])) by (node)`, opts.LonghornNamespace, queryRange),
	}

	var metricResults []*suites.MetricResult
	for _, query := range validityCheckQueries {
		v, _, err := prom.RunInstant(ctx, s.PromClient, query)
		result := &suites.MetricResult{
			Query:   query,
			Samples: v,
		}
		if err != nil {
			result.Err = err.Error()
		} else if len(v) == 0 {
			result.Err = fmt.Sprintf("no samples returned for volume validity check query %q", query)
		}
		metricResults = append(metricResults, result)
	}

	for _, query := range overheadQueries {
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
	return metricResults
}

func overrideKBenchSpec(runID string, job *batchv1.Job, opts *KBenchOptions) {
	fileName := fmt.Sprintf("/volume/hvperf-%s.perf", runID)
	job.Spec.Template.Spec.HostNetwork = false
	job.Spec.Template.Spec.Containers[0].Command = []string{} // use kbench default entrypoint
	job.Spec.Template.Spec.Containers[0].Env = []corev1.EnvVar{
		{Name: "MODE", Value: string(opts.Mode)},
		{Name: "FILE_NAME", Value: fileName},
		{Name: "SIZE", Value: opts.TestSize},
		{Name: "CPU_IDLE_PROF", Value: string(opts.CPUIdleProf)},
		{Name: "IOPS_BS", Value: opts.IOPSBlockSize},
		{Name: "IOPS_IODEPTH", Value: strconv.Itoa(opts.IOPSIoDepth)},
		{Name: "IOPS_NUMJOBS", Value: strconv.Itoa(opts.IOPSNumJobs)},
		{Name: "BW_BS", Value: opts.BandwidthBlockSize},
		{Name: "BW_IODEPTH", Value: strconv.Itoa(opts.BandwidthIoDepth)},
		{Name: "BW_NUMJOBS", Value: strconv.Itoa(opts.BandwidthNumJobs)},
		{Name: "LAT_BS", Value: opts.LatencyBlockSize},
		{Name: "LAT_IODEPTH", Value: strconv.Itoa(opts.LatencyIoDepth)},
		{Name: "LAT_NUMJOBS", Value: strconv.Itoa(opts.LatencyNumJobs)},
	}

	// NewKBenchOptions validates the CPU and memory resource values, so we can
	// safely assume they are valid here.
	job.Spec.Template.Spec.Containers[0].Resources = corev1.ResourceRequirements{
		Limits: corev1.ResourceList{
			corev1.ResourceCPU:    resource.MustParse(opts.KBenchLimitCPU),
			corev1.ResourceMemory: resource.MustParse(opts.KBenchLimitMem),
		},
		Requests: corev1.ResourceList{
			corev1.ResourceCPU:    resource.MustParse(opts.KBenchRequestCPU),
			corev1.ResourceMemory: resource.MustParse(opts.KBenchRequestMem),
		},
	}
}

func overrideSidecarSpec(job *batchv1.Job, opts *KBenchOptions) {
	sidecar := corev1.Container{
		Name:            opts.SidecarContainerName,
		Image:           opts.KBenchImageName + ":" + opts.KBenchImageTag,
		ImagePullPolicy: corev1.PullIfNotPresent,
		Command:         []string{"/bin/bash", "-c", fmt.Sprintf("sleep %v", opts.JobActiveDeadline.Seconds())},
	}
	job.Spec.Template.Spec.Containers = append(job.Spec.Template.Spec.Containers, sidecar)
}

func overrideKBenchPVCMount(job *batchv1.Job, pvc *corev1.PersistentVolumeClaim) error {
	if len(job.Spec.Template.Spec.Containers) < 2 {
		return fmt.Errorf("job spec must have at least 2 containers, got %d", len(job.Spec.Template.Spec.Containers))
	}

	// the /temp part is hard coded in kbench run.sh script
	job.Spec.Template.Spec.Containers[0].VolumeMounts = []corev1.VolumeMount{
		{Name: "testdata", MountPath: "/volume/"},
		{Name: "metadata", MountPath: "/temp"},
	}
	job.Spec.Template.Spec.Containers[1].VolumeMounts = []corev1.VolumeMount{
		{Name: "metadata", MountPath: "/temp"},
	}
	job.Spec.Template.Spec.Volumes = []corev1.Volume{
		{
			Name: "testdata",
			VolumeSource: corev1.VolumeSource{
				PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
					ClaimName: pvc.GetName(),
				},
			},
		},
		{
			Name: "metadata",
			VolumeSource: corev1.VolumeSource{
				EmptyDir: &corev1.EmptyDirVolumeSource{},
			},
		},
	}
	return nil
}

func (s *KBenchSuite) OptionsSchema() (suites.Options, error) {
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

func (s *KBenchSuite) Requirements() []suites.Requirement {
	return []suites.Requirement{
		suites.RequirementKBenchPodMinCPU,
		suites.RequirementSoftMonitoringAddOnEnabled,
		suites.RequirementPodExecAllowed,
	}
}

func (s *KBenchSuite) SetClients(clients *suites.Clients) {
	s.Clients = clients
}

func (s *KBenchSuite) SetProgressReporter(reporter *suites.ProgressReporter) {
	s.ProgressReporter = reporter
}

type KBenchOptions struct {
	*options.GlobalOptions `mapstructure:",squash" yaml:"-"`

	BandwidthBlockSize   string          `yaml:"bandwidthBlockSize"`
	BandwidthIoDepth     int             `yaml:"bandwidthIoDepth"`
	BandwidthNumJobs     int             `yaml:"bandwidthNumJobs"`
	CPUIdleProf          CPUIdleProfType `yaml:"cpuIdleProf"`
	IOPSBlockSize        string          `yaml:"iopsBlockSize"`
	IOPSIoDepth          int             `yaml:"iopsIoDepth"`
	IOPSNumJobs          int             `yaml:"iopsNumJobs"`
	KBenchImageName      string          `yaml:"kbenchImageName"`
	KBenchImageTag       string          `yaml:"kbenchImageTag"`
	KBenchLimitCPU       string          `yaml:"kbenchLimitCPU"`
	KBenchLimitMem       string          `yaml:"kbenchLimitMem"`
	KBenchRequestCPU     string          `yaml:"kbenchRequestCPU"`
	KBenchRequestMem     string          `yaml:"kbenchRequestMem"`
	KBenchOutputFormat   string          `yaml:"-"`
	LatencyBlockSize     string          `yaml:"latencyBlockSize"`
	LatencyIoDepth       int             `yaml:"latencyIoDepth"`
	LatencyNumJobs       int             `yaml:"latencyNumJobs"`
	Mode                 ModeType        `yaml:"mode"`
	PVCBoundTimeout      time.Duration   `yaml:"pvcBoundTimeout"`
	PVCStorageClassName  string          `yaml:"pvcStorageClassName"`
	PVCStorageSize       string          `yaml:"pvcStorageSize"`
	SidecarContainerName string          `yaml:"-"`
	TestSize             string          `yaml:"testSize"`
}

const (
	kbenchOutputFormatDefault = ""
	kbenchOutputFormatJSON    = "json"
)

// NewKBenchOptions returns the options for the kbench test suite. It merges the
// default global options with the default kbench options, giving precedence to
// any override options.
func NewKBenchOptions(suiteName string) (*KBenchOptions, error) {
	opts, err := defaultOptions()
	if err != nil {
		return nil, err
	}
	if outputFormat := viper.GetString("outputFormat"); outputFormat == "json" {
		opts.KBenchOutputFormat = kbenchOutputFormatJSON
	}

	// apply overrides, if any
	if err := options.DecodeKey("global", &opts.GlobalOptions); err != nil {
		return nil, err
	}
	if err := options.DecodeKey(suiteName, &opts); err != nil {
		return nil, fmt.Errorf("failed to unmarshal options for suite %s: %w", suiteName, err)
	}

	// validate cpu and memory resource values
	if _, err := resource.ParseQuantity(opts.KBenchLimitCPU); err != nil {
		return nil, fmt.Errorf("failed to parse kbench limit cpu %s: %v", opts.KBenchLimitCPU, err)
	}
	if _, err := resource.ParseQuantity(opts.KBenchLimitMem); err != nil {
		return nil, fmt.Errorf("failed to parse kbench limit memory %s: %v", opts.KBenchLimitMem, err)
	}
	if _, err := resource.ParseQuantity(opts.KBenchRequestCPU); err != nil {
		return nil, fmt.Errorf("failed to parse kbench request cpu %s: %v", opts.KBenchRequestCPU, err)
	}
	if _, err := resource.ParseQuantity(opts.KBenchRequestMem); err != nil {
		return nil, fmt.Errorf("failed to parse kbench request memory %s: %v", opts.KBenchRequestMem, err)
	}

	// ensure test size is smaller than pvc storage size
	testSize, err := resource.ParseQuantity(opts.TestSize)
	if err != nil {
		return nil, err
	}
	pvcStorageSize, err := resource.ParseQuantity(opts.PVCStorageSize)
	if err != nil {
		return nil, err
	}

	if testSize.Cmp(pvcStorageSize) >= 0 {
		return nil, fmt.Errorf("test size %s must be smaller than PVC storage size %s", opts.TestSize, opts.PVCStorageSize)
	}

	return opts, nil
}

func defaultOptions() (*KBenchOptions, error) {
	return &KBenchOptions{
		GlobalOptions: options.NewGlobalOptions(),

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
		KBenchOutputFormat:   kbenchOutputFormatDefault,
		SidecarContainerName: "sidecar",
		PVCBoundTimeout:      300 * time.Second,
		PVCStorageClassName:  "", // use cluster default storage class
		PVCStorageSize:       "33Gi",
	}, nil
}

type CPUIdleProfType string

const (
	CPUIdleProfDisabled CPUIdleProfType = "disabled"
	CPUIdleProfEnabled  CPUIdleProfType = "enabled"
)

type ModeType string

const (
	ModeFull              ModeType = "full"
	ModeRandReadIOPS      ModeType = "random-read-iops"
	ModeRandReadLatency   ModeType = "random-read-latency"
	ModeRandWriteIOPS     ModeType = "random-write-iops"
	ModeRandWriteLatency  ModeType = "random-write-latency"
	ModeSeqReadBandwidth  ModeType = "sequential-read-bandwidth"
	ModeSeqWriteBandwidth ModeType = "sequential-write-bandwidth"
)
