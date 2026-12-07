package density

import (
	"errors"
	"fmt"
	"time"

	"github.com/harvester/hvperf/internal/suites/options"
	"github.com/harvester/hvperf/pkg/resource"
)

// Options is the density block of hvperf.yaml.
type Options struct {
	*options.GlobalOptions `mapstructure:",squash" yaml:"-"`

	BatchSize        int           `yaml:"batchSize"`
	BatchWaitTimeout time.Duration `yaml:"batchWaitTimeout"`
	MaxVMs           int           `yaml:"maxVMs"`
	VMI              resource.VMI  `yaml:"vmi"`
}

func NewOptions(suiteName string) (Options, error) {
	opts, err := defaultOptions()
	if err != nil {
		return Options{}, err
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

func defaultOptions() (Options, error) {
	return Options{
		GlobalOptions:    options.NewGlobalOptions(),
		BatchSize:        10,
		BatchWaitTimeout: time.Minute * 5,
		MaxVMs:           100,
		VMI: resource.VMI{
			ContainerDisk: "quay.io/kubevirt/cirros-container-disk-demo:latest",
			LimitCPU:      "",
			LimitMemory:   "",
			RequestCPU:    "100m",
			RequestMemory: "90Mi",
		},
	}, nil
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
