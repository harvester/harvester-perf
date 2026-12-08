package tmpl

const SuiteTmpl = `package {{ .PackageName | lower }}

func init() {
	suites.Register(New{{ .Name | title }}Suite())
}

var _ suites.Suite = &{{ .Name | title }}Suite{}

// {{ .Name | title }}Suite implements test suite to ....
type {{ .Name | title }}Suite struct {
	suites.SuiteMarshaler
	*suites.ProgressReporter
	*suites.Clients
}

// New{{ .Name | title }}Suite creates a new instance of {{ .Name | title }}Suite with the
// provided options.
func New{{ .Name | title }}Suite() *{{ .Name | title }}Suite {
	s := &{{ .Name | title }}Suite{}
	s.Marshal = s
	return s
}

func (s *{{ .Name | title }}Suite) Name() string {
	return {{ printf "%q" .Name | lower }}
}

func (s *{{ .Name | title }}Suite) Description() string {
	return {{ printf "%q" .Description }}
}

func (s *{{ .Name | title }}Suite) IsExclusive() bool {
	// an exclusive test suite is one that should not be run in parallel with other
	// test suites because it mutates the cluster state and imposes stress on the 
	// cluster with the potential of degrading the cluster performance.
	// possible reasons why this test suite may be non-exclusive:
	// * it performs read-only operations on the cluster
	// * it does not run stress or load generators on the cluster
	return true
}

func (s *{{ .Name | title }}Suite) RunE(
	ctx context.Context,
	runID string,
	namespace string,
) suites.SuiteResult {
	log := klog.FromContext(ctx)

	toolsDir := viper.GetString("toolsDir")
	if toolsDir == "" {
		return suites.NewSuiteResult(s.Name(), runID).
			WithError(fmt.Errorf("failed to run test suite - toolsDir is not set"))
	}
	outputFormat := viper.GetString("outputFormat")

	o, err := New{{ .Name | title }}Options(s.Name(), toolsDir, outputFormat)
	if err != nil {
		return suites.NewSuiteResult(s.Name(), runID).WithError(fmt.Errorf("failed to create {{ .Name | title }} options: %w", err))
	}
	log.V(1).Info("test suite options", "options", o)
	
	// list of case results to be reported in the suite result
	var caseResults []*suites.CaseResult

	// include test case preparation and execution logic here
	// ......

	// convert the suite options to suite params for reporting in the suite result
	suiteParams, err := suites.ToSuiteParams(o)
	if err != nil {
		// just log the params conversion error, don't fail the suite. the only effect
		// is that the suite params won't be reported in the results.
		log.V(1).Error(err, "failed to convert suite options to suite params")
	}

	// wrap the case results and suite params in a SuiteResult and return it
	return suites.NewSuiteResult(s.Name(), runID).WithParams(suiteParams).WithResults(caseResults)
}

// OptionsSchema returns the schema of the options that is used to generate the
// user configuration file for this test suite. This config file is used to
// override options (parameters) of the test suite and its test tools.
func (s *{{ .Name | title }}Suite) OptionsSchema() (suites.Options, error) {
	opts, err := defaultOptions("")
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

func (s *{{ .Name | title }}Suite) Requirements() []suites.Requirement {
	// see pkg/suites/suite.go#Requirement for the list of test suite requirements 
	// that can be specified here.
	return []suites.Requirement{}
}

func (s *{{ .Name | title }}Suite) SetClients(clients *suites.Clients) {
	s.Clients = clients
}

func (s *{{ .Name | title }}Suite) SetProgressReporter(progressReporter *suites.ProgressReporter) {
	s.ProgressReporter = progressReporter
}

type {{ .Name | title }}Options struct {
	// define the options (parameters) that can be used to configure the behaviour 
	// of the test suite, and its test tools here
	*options.GlobalOptions {{ .GlobalOptionsFieldTag }}

}

func New{{ .Name | title }}Options(suiteName, toolsDir, outputFormat string) (*{{ .Name | title }}Options, error) {
	opts, err := defaultOptions(toolsDir)
	if err != nil {
		return nil, err
	}

	// configure options that can passed to the test tools of this suite to output
	// JSON formatted results. JSON output format is useful when agent parses the
	// output of the test tools to generate metrics and reports comparision.
	if outputFormat == "json" {}

	// apply overrides, if any
	if err := options.DecodeKey("global", &opts.GlobalOptions); err != nil {
		return nil, err
	}
	if err := options.DecodeKey(suiteName, &opts); err != nil {
		return nil, err
	}

	return opts, nil
}

func defaultOptions(toolsDir string) (*{{ .Name | title }}Options, error) {
	// create a new instance of the suite options with default values, and return it.
	// default values can be hard-coded here.
	return &{{ .Name | title }}Options{
		GlobalOptions: options.NewGlobalOptions(),

		// add more default options here
	}, nil
}`
