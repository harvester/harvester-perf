package density

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/harvester/hvperf/pkg/resource"
	"github.com/harvester/hvperf/pkg/suites"
)

func TestDecodeOptionsOverridesProvidedFields(t *testing.T) {
	t.Run("override one field", func(t *testing.T) {
		override := suites.Options{
			"batchWaitTimeout": "90s",
			"maxVMs":           1000,
			"vmi": suites.Options{
				"requestCPU": "200m",
			},
		}
		got, err := NewOptions(override)
		if err != nil {
			t.Fatalf("NewOptions() error = %v, want nil", err)
		}

		want := Options{
			BatchSize:             10,
			BatchWaitTimeout:      90 * time.Second,
			EtcdNamespace:         "kube-system",
			MaxVMs:                1000,
			NamespaceReadyTimeout: 300 * time.Second,
			VMI: resource.VMI{
				ContainerDisk: "quay.io/kubevirt/cirros-container-disk-demo:latest",
				RequestMemory: "90Mi",
				RequestCPU:    "200m",
			},
		}

		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("NewOptions() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("override multiple fields", func(t *testing.T) {
		override := suites.Options{
			"batchWaitTimeout": "100s",
			"maxVMs":           2000,
			"vmi": suites.Options{
				"containerDisk": "quay.io/kubevirt/ubuntu-demo:latest",
				"requestCPU":    "200m",
				"requestMemory": "128Mi",
			},
		}
		got, err := NewOptions(override)
		if err != nil {
			t.Fatalf("NewOptions() error = %v, want nil", err)
		}

		want := Options{
			BatchSize:             10,
			BatchWaitTimeout:      100 * time.Second,
			EtcdNamespace:         "kube-system",
			MaxVMs:                2000,
			NamespaceReadyTimeout: 300 * time.Second,
			VMI: resource.VMI{
				ContainerDisk: "quay.io/kubevirt/ubuntu-demo:latest",
				RequestMemory: "128Mi",
				RequestCPU:    "200m",
			},
		}

		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("NewOptions() mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("override resource limits", func(t *testing.T) {
		override := suites.Options{
			"vmi": suites.Options{
				"limitCPU":    "200m",
				"limitMemory": "128Mi",
			},
		}
		got, err := NewOptions(override)
		if err != nil {
			t.Fatalf("NewOptions() error = %v, want nil", err)
		}

		want := Options{
			BatchSize:             10,
			BatchWaitTimeout:      5 * time.Minute,
			EtcdNamespace:         "kube-system",
			MaxVMs:                100,
			NamespaceReadyTimeout: 300 * time.Second,
			VMI: resource.VMI{
				ContainerDisk: "quay.io/kubevirt/cirros-container-disk-demo:latest",
				LimitMemory:   "128Mi",
				LimitCPU:      "200m",
				RequestMemory: "90Mi",
				RequestCPU:    "100m",
			},
		}

		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("NewOptions() mismatch (-want +got):\n%s", diff)
		}
	})
}
