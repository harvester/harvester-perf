package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	apierrs "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/klog/v2"

	"github.com/harvester/hvperf/pkg/suites"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.yaml.in/yaml/v4"
)

var (
	runCmdClients        *suites.Clients
	keepAlive            bool
	monitoringServiceURL string
	configFile           string
	progress             *suites.ProgressReporter
)

// runCmd represents the run command
var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run the performance test suites",
	Long: `Run the performance test suites.

Works with a single test suite or multiple test suites. The test suites can be
specified as a list of comma-separated arguments.`,
	Args: cobra.MinimumNArgs(1),
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		clientSets, err := configureClients()
		if err != nil {
			return err
		}
		runCmdClients = clientSets

		// if config file is provided, read them into viper
		if configFile != "" {
			viper.SetConfigFile(configFile)
			viper.SetConfigType("yaml")
			if err := viper.ReadInConfig(); err != nil {
				return fmt.Errorf("failed to read config file %q: %w", configFile, err)
			}

			if err := validateConfig(); err != nil {
				return err
			}
		}

		toolsDir, err := toolsDirPath()
		if err != nil {
			return err
		}
		viper.Set("toolsDir", toolsDir)

		outputFormat := *k8sPrintFlags.OutputFormat
		if err := supportedOutputFormat(outputFormat); err != nil {
			return err
		}
		viper.Set("outputFormat", outputFormat)

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		argSuites := strings.Split(args[0], ",")
		testSuites, err := suites.Find(argSuites)
		if err != nil {
			return err
		}

		results := runSuites(cmd.Context(), testSuites)
		return outRun(results)
	},
}

func init() {
	rootCmd.AddCommand(runCmd)

	runCmd.PersistentFlags().BoolVar(&keepAlive, "keep-alive", false,
		fmt.Sprintf("Keep the test namespace and all its resources after test suite execution. Only works if the namespace is %s. Cleanup is skipped for custom namespace", suites.DefaultNamespace))
	runCmd.PersistentFlags().StringVar(&monitoringServiceURL, "monitoring-url", "",
		"Prometheus HTTP API base URL. Defaults to the in-cluster Prometheus service proxy.")
	runCmd.PersistentFlags().StringVar(&configFile, "config", "",
		"Path to config file (YAML) used to override test suite default parameters. If omitted, the test suite default parameters are used.")

	k8sConfigFlags.AddFlags(runCmd.PersistentFlags())
	k8sPrintFlags.AddFlags(runCmd)
	for _, c := range runCmd.Commands() {
		k8sPrintFlags.AddFlags(c)
	}
}

func runSuites(
	ctx context.Context,
	testSuites []suites.Suite,
) []*suites.SuiteResult {
	var (
		results []*suites.SuiteResult
		runID   = time.Now().Format("20060102150405")
	)
	progress = suites.NewProgressReporter(os.Stderr, runID, len(testSuites))
	log := klog.FromContext(ctx).WithValues("runID", runID)

	namespace, cleanup := namespaceDefaultOrProvided()
	defer func() {
		if err := cleanup(); err != nil {
			log.V(1).Error(err, "failed to cleanup test namespace")
		}
	}()

	log = log.WithValues("testNamespace", namespace)
	for i, suite := range testSuites {
		suite = suites.WithClients(suite, runCmdClients)
		suite = suites.WithProgressReporter(suite, progress)

		sctx := klog.NewContext(ctx, log.WithValues("suiteName", suite.Name()))
		result := runSuite(sctx, runID, namespace, suite, i+1)
		result.LogErrsIfVerbose(sctx)
		results = append(results, &result)
	}
	return results
}

func runSuite(ctx context.Context, runID, namespace string, testSuite suites.Suite, i int) suites.SuiteResult {
	start := time.Now()
	progress.SuiteStart(ctx, testSuite.Name(), i)
	defer func() {
		progress.SuiteDone(ctx, testSuite.Name(), i, time.Since(start))
	}()

	return testSuite.RunE(ctx, runID, namespace)
}

// outRun outputs the results of the test suites in the specified format (json,
// yaml, or text). The slice of results is always marshaled and printed, even if
// there are errors. This ensures useful partial results are not discarded.
func outRun(results []*suites.SuiteResult) error {
	var (
		out []byte
		err error
	)
	switch viper.GetString("outputFormat") {
	case "json":
		out, err = json.MarshalIndent(results, "", "  ")
		if err != nil {
			return err
		}
	case "yaml":
		out, err = yaml.Marshal(results)
		if err != nil {
			return err
		}
	case "text":
		fallthrough
	default:
		var s []string
		for _, result := range results {
			s = append(s, result.String())
		}
		out = []byte(strings.Join(s, "\n"))
	}
	_, err = fmt.Fprintf(os.Stdout, "%s", out)
	return err
}

func namespaceDefaultOrProvided() (string, func() error) {
	namespace := suites.DefaultNamespace
	if k8sConfigFlags.Namespace != nil && *k8sConfigFlags.Namespace != "" {
		namespace = *k8sConfigFlags.Namespace
	}

	cleanup := func() error {
		if !keepAlive && namespace == suites.DefaultNamespace {
			if err := runCmdClients.K8sClientSet.CoreV1().Namespaces().Delete(context.Background(), namespace, metav1.DeleteOptions{}); err != nil {
				if !apierrs.IsNotFound(err) {
					return fmt.Errorf("failed to delete test namespace %q: %w", namespace, err)
				}
			}
		}
		return nil
	}
	return namespace, cleanup
}

func supportedOutputFormat(format string) error {
	if format != "" && format != "json" {
		return fmt.Errorf("unsupported output format %q, supported formats are: json", format)
	}
	return nil
}

func validateConfig() error {
	// check for non-existent top-level keys in the config file. The known top-level
	// keys should match the names of the test suites, plus "global" for global options.
	var unknownKeys []string
	for key := range viper.AllSettings() {
		// 'global' is a known top-level key
		if key == "global" {
			continue
		}

		known := false
		for _, suite := range suites.All() {
			if suite.Name() == key {
				known = true
				break
			}
		}
		if !known {
			unknownKeys = append(unknownKeys, key)
		}
	}

	sort.Strings(unknownKeys)
	if len(unknownKeys) > 0 {
		return fmt.Errorf("unknown configuration keys: %s", strings.Join(unknownKeys, ", "))
	}
	return nil
}
