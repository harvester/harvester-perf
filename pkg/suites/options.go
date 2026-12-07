package suites

const (
	DefaultNamespace            = "harvester-perf-system"
	DefaultPrimaryContainerName = "hvperf"
)

// Options contains custom options for test suites. The keys are the names of the
// test suites, and the values are the options for each suite.
type Options map[string]any

func (o Options) Len() int {
	return len(o)
}
