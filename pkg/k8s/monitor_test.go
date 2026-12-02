package k8s_test

import (
	"testing"
	"time"

	"github.com/harvester/hvperf/pkg/k8s"
	monv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestPodMonitorJobName(t *testing.T) {
	cases := []struct {
		name, namespace, pmName, want string
	}{
		{"namespace and name joined by slash", "ns", "etcd-benchmark", "ns/etcd-benchmark"},
		{"other namespace", "hvperf-run-1", "pm", "hvperf-run-1/pm"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pm := &monv1.PodMonitor{ObjectMeta: metav1.ObjectMeta{Namespace: tc.namespace, Name: tc.pmName}}
			if got := k8s.PodMonitorJobName(pm); got != tc.want {
				t.Errorf("PodMonitorJobName() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPodMonitorOptionValidate(t *testing.T) {
	cases := []struct {
		name    string
		opts    k8s.PodMonitorOption
		wantErr bool
	}{
		{"valid: interval equal to scrape timeout", k8s.PodMonitorOption{EtcdCount: 1, ScrapeInterval: 10 * time.Second}, false},
		{"valid: three etcd members, 30s", k8s.PodMonitorOption{EtcdCount: 3, ScrapeInterval: 30 * time.Second}, false},
		{"valid: one minute", k8s.PodMonitorOption{EtcdCount: 1, ScrapeInterval: time.Minute}, false},

		{"etcd count zero", k8s.PodMonitorOption{EtcdCount: 0, ScrapeInterval: 10 * time.Second}, true},
		{"etcd count negative", k8s.PodMonitorOption{EtcdCount: -1, ScrapeInterval: 10 * time.Second}, true},

		// scrape intervals must be larger than the hardcoded scrape timeout of 10 seconds
		{"interval zero", k8s.PodMonitorOption{EtcdCount: 1, ScrapeInterval: 0}, true},
		{"interval 1ns", k8s.PodMonitorOption{EtcdCount: 1, ScrapeInterval: time.Nanosecond}, true},
		{"interval 5s", k8s.PodMonitorOption{EtcdCount: 1, ScrapeInterval: 5 * time.Second}, true},
		{"interval 9s", k8s.PodMonitorOption{EtcdCount: 1, ScrapeInterval: 9 * time.Second}, true},
		{"interval 9999ms", k8s.PodMonitorOption{EtcdCount: 1, ScrapeInterval: 9999 * time.Millisecond}, true},
		{"interval 1500ms", k8s.PodMonitorOption{EtcdCount: 1, ScrapeInterval: 1500 * time.Millisecond}, true},

		{"interval 10500ms not whole seconds", k8s.PodMonitorOption{EtcdCount: 1, ScrapeInterval: 10500 * time.Millisecond}, true},
		{"interval 10s+1ns not whole seconds", k8s.PodMonitorOption{EtcdCount: 1, ScrapeInterval: 10*time.Second + time.Nanosecond}, true},
		{"interval 1m500ms not whole seconds", k8s.PodMonitorOption{EtcdCount: 1, ScrapeInterval: time.Minute + 500*time.Millisecond}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.opts.Validate()
			if (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
