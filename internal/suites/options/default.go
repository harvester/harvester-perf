package options

import (
	"time"

	"github.com/harvester/hvperf/pkg/suites"
)

// GlobalOptions holds the global options common for all test suites.
type GlobalOptions struct {
	EtcdNamespace                      string
	EtcdReadyTimeout                   time.Duration
	JobActiveDeadline                  time.Duration
	JobPodImageName                    string
	JobPodImageTag                     string
	JobPodNode                         string
	JobPodTTLAfterFinished             time.Duration
	JobPodReadyTimeout                 time.Duration
	JobSuspend                         bool
	LonghornNamespace                  string
	MonitoringAddonName                string
	MonitoringNamespace                string
	MonitoringPodMonitorScrapeInterval time.Duration
	MonitoringWaitPodMonitorTimeout    time.Duration
	NamespaceReadyTimeout              time.Duration
	PrimaryContainerName               string `mapstructure:"-"`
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
