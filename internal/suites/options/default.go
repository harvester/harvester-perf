package options

import (
	"time"

	"github.com/harvester/hvperf/pkg/suites"
	"go.yaml.in/yaml/v4"
)

// GlobalOptions holds the global options common for all test suites.
type GlobalOptions struct {
	EtcdNamespace                      string        `yaml:"etcdNamespace"`
	EtcdReadyTimeout                   time.Duration `yaml:"etcdReadyTimeout"`
	JobActiveDeadline                  time.Duration `yaml:"jobActiveDeadline"`
	JobPodImageName                    string        `yaml:"jobPodImageName"`
	JobPodImageTag                     string        `yaml:"jobPodImageTag"`
	JobPodNode                         string        `yaml:"jobPodNode"`
	JobPodTTLAfterFinished             time.Duration `yaml:"jobPodTTLAfterFinished"`
	JobPodReadyTimeout                 time.Duration `yaml:"jobPodReadyTimeout"`
	JobSuspend                         bool          `yaml:"jobSuspend"`
	LonghornNamespace                  string        `yaml:"longhornNamespace"`
	MonitoringAddonName                string        `yaml:"monitoringAddonName"`
	MonitoringNamespace                string        `yaml:"monitoringNamespace"`
	MonitoringPodMonitorScrapeInterval time.Duration `yaml:"monitoringPodMonitorScrapeInterval"`
	MonitoringWaitPodMonitorTimeout    time.Duration `yaml:"monitoringWaitPodMonitorTimeout"`
	NamespaceReadyTimeout              time.Duration `yaml:"namespaceReadyTimeout"`
	PrimaryContainerName               string        `yaml:"-"`
}

// NewGlobalOptions returns the default global options for all test suites.
func NewGlobalOptions() *GlobalOptions {
	return &GlobalOptions{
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
		NamespaceReadyTimeout:              300 * time.Second, // accommodate for cleanup in back-to-back test runs
		PrimaryContainerName:               suites.DefaultPrimaryContainerName,
	}
}

func GlobalSuiteOptions() (suites.Options, error) {
	opts := NewGlobalOptions()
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
