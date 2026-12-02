package k8s

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/harvester/hvperf/pkg/suites"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/wait"
	metav1apply "k8s.io/client-go/applyconfigurations/meta/v1"

	monv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	monv1apply "github.com/prometheus-operator/prometheus-operator/pkg/client/applyconfiguration/monitoring/v1"
	promv1 "github.com/prometheus/client_golang/api/prometheus/v1"
)

var addonGVR = schema.GroupVersionResource{
	Group:    "harvesterhci.io",
	Version:  "v1beta1",
	Resource: "addons",
}

const scrapeTimeout = 10 * time.Second

// MonitoringEnabled checks if the rancher-monitoring addon is enabled in the
// specified namespace.
func MonitoringEnabled(ctx context.Context, c *suites.Clients, namespace, name string) (bool, error) {
	addon, err := c.DynClientSet.
		Resource(addonGVR).
		Namespace(namespace).
		Get(ctx, name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("getting rancher-monitoring addon: %w", err)
	}

	enabled, found, err := unstructured.NestedBool(addon.Object, "spec", "enabled")
	if err != nil {
		return false, fmt.Errorf("monitoring addon reading spec.enabled: found=%v: %w", found, err)
	}
	if !found {
		return false, nil
	}
	return enabled, nil
}

// EnsurePodMonitor ensures that the specified PodMonitor exists. It returns an
// error if any occurred during the process. The function waits until Prometheus
// has scraped opts.EtcdCount healthy targets before returning.
func EnsurePodMonitor(
	ctx context.Context,
	clients *suites.Clients,
	suiteName string,
	runID string,
	opts *PodMonitorOption,
) (*monv1.PodMonitor, error) {
	if err := opts.Validate(); err != nil {
		return nil, err
	}

	var (
		applyConfig       = monv1apply.PodMonitor(opts.Name, opts.Namespace).WithLabels(defaultLabelSelector(suiteName, runID).MatchLabels)
		namespaceSelector = monv1apply.NamespaceSelector().WithMatchNames(opts.TargetNamespace)
		selector          = metav1apply.LabelSelector().WithMatchLabels(opts.LabelSelector)
		metricsEndpoints  = monv1apply.PodMetricsEndpoint().
					WithInterval(monv1.Duration(opts.ScrapeInterval.String())).
					WithPort(opts.MetricsPortName).
					WithPath(opts.MetricsPath).
					WithScheme(monv1.Scheme(opts.EndpointScheme)).
					WithScrapeTimeout(monv1.Duration(scrapeTimeout.String()))
	)
	applyConfigSpec := monv1apply.PodMonitorSpec().
		WithNamespaceSelector(namespaceSelector).
		WithSelector(selector).
		WithPodMetricsEndpoints(metricsEndpoints)

	applyConfig = applyConfig.WithSpec(applyConfigSpec)
	podMonitor, err := clients.MonClientSet.MonitoringV1().PodMonitors(opts.Namespace).Apply(ctx, applyConfig, metav1.ApplyOptions{
		FieldManager: DefaultSSAFieldManager,
	})
	if err != nil {
		return nil, err
	}

	now := time.Now()
	var waitErr error
	if err := wait.PollUntilContextTimeout(ctx, opts.ScrapeInterval/2, opts.WaitTimeout, true, func(ctx context.Context) (bool, error) {
		// keep polling for the etcd metrics job to be ready until timeout expired,
		// ignoring any errors to keep the wait alive.
		// intermediate errors are recorded using waitErr, but only the final waitErr
		// is returned to the caller.
		waitErr = nil
		targets, err := clients.PromClient.Targets(ctx)
		if err != nil {
			waitErr = fmt.Errorf("failed to get prometheus targets... retrying: %w", err)
			return false, nil
		}

		var readyCount int
		for _, t := range targets.Active {
			if string(t.Labels["job"]) == PodMonitorJobName(podMonitor) &&
				t.Health == promv1.HealthGood &&
				!t.LastScrape.IsZero() &&
				t.LastScrape.After(now.Add(opts.ScrapeInterval)) {
				readyCount += 1
			}
		}

		return readyCount == opts.EtcdCount, nil
	}); err != nil {
		return podMonitor, errors.Join(waitErr, err)
	}
	return podMonitor, nil
}

// PodMonitorJobName returns the Prometheus job label that prometheus-operator
// assigns to targets of pm when spec.jobLabel is unset.
func PodMonitorJobName(pm *monv1.PodMonitor) string {
	return pm.GetNamespace() + "/" + pm.GetName()
}

type PodMonitorOption struct {
	Name            string
	Namespace       string
	EndpointScheme  string
	EtcdCount       int
	LabelSelector   map[string]string
	MetricsPortName string
	MetricsPath     string
	TargetNamespace string
	ScrapeInterval  time.Duration
	WaitTimeout     time.Duration
}

func (o *PodMonitorOption) Validate() error {
	if o.EtcdCount <= 0 {
		return fmt.Errorf("etcd count must be greater than 0, got %d", o.EtcdCount)
	}

	if o.ScrapeInterval < scrapeTimeout {
		return fmt.Errorf("scrape interval %s is less than scrape timeout %s", o.ScrapeInterval, scrapeTimeout)
	}

	if o.ScrapeInterval%time.Second != 0 {
		return fmt.Errorf("scrape interval %s must be whole seconds", o.ScrapeInterval)
	}

	return nil
}
