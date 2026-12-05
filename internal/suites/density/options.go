package density

import (
	"errors"
	"fmt"
	"time"

	"github.com/harvester/hvperf/internal/suites/options"
	"github.com/harvester/hvperf/pkg/resource"
	apiresource "k8s.io/apimachinery/pkg/api/resource"
)

// Options is the density block of hvperf.yaml.
type Options struct {
	*options.GlobalOptions `mapstructure:",squash"`

	BatchSize        int           `yaml:"batchSize"`
	BatchWaitTimeout time.Duration `yaml:"batchWaitTimeout"`
	MaxVMs           int           `yaml:"maxVMs"`
	VMI              resource.VMI  `yaml:"vmi"`
}

func NewOptions(suiteName string) (Options, error) {
	requestCPU, err := apiresource.ParseQuantity("100m")
	if err != nil {
		return Options{}, fmt.Errorf("failed to parse requestCPU: %w", err)
	}
	requestMemory, err := apiresource.ParseQuantity("90Mi")
	if err != nil {
		return Options{}, fmt.Errorf("failed to parse requestMemory: %w", err)
	}

	opts := Options{
		GlobalOptions:    options.NewGlobalOptions(),
		BatchSize:        10,
		BatchWaitTimeout: time.Minute * 5,
		MaxVMs:           100,
		VMI: resource.VMI{
			ContainerDisk: "quay.io/kubevirt/cirros-container-disk-demo:latest",
			RequestCPU:    requestCPU,
			RequestMemory: requestMemory,
		},
	}

	// apply overrides, if any
	if err := options.DecodeKey("global", &opts.GlobalOptions); err != nil {
		return Options{}, err
	}
	if err := options.DecodeKey(suiteName, &opts); err != nil {
		return Options{}, err
	}

	return opts, nil
}

func (o Options) Validate() error {
	if o.MaxVMs < 0 {
		return fmt.Errorf("maxVMs must be non-negative, got %d", o.MaxVMs)
	}
	if o.BatchSize <= 0 {
		return fmt.Errorf("batchSize must be positive, got %d", o.BatchSize)
	}
	if o.BatchWaitTimeout <= 0 {
		return fmt.Errorf("batchWaitTimeout must be positive, got %s", o.BatchWaitTimeout)
	}
	if o.VMI.ContainerDisk == "" {
		return errors.New("vmi.containerDisk must not be empty")
	}
	return nil
}
