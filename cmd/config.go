package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/harvester/hvperf/internal/suites/options"
	"github.com/harvester/hvperf/pkg/suites"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.yaml.in/yaml/v4"
	"k8s.io/klog/v2"
)

var (
	configFilePath string

	configCmd = &cobra.Command{
		Use:   "config",
		Short: "Support user-facing configuration for overriding test suites parameters",
		Long:  `Support user-facing configuration for overriding test suites parameters.`,
	}

	configTemplateCmd = &cobra.Command{
		Use:   "template",
		Args:  cobra.NoArgs,
		Short: "Generate a configuration template for overriding test suites parameters",
		Long: `Generate a configuration template for overriding test suites parameters.

The configuration file can be used with 'run --config <config-filepath>' to override the default parameters of the test suites.
`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return configTemplate()
		},
	}

	configValidateCmd = &cobra.Command{
		Use:   "validate",
		Args:  cobra.NoArgs,
		Short: "Validate a configuration file against the test suites schemas",
		Long: `Validate a configuration file against the test suites schemas.

Use this command to validate the configuration file before passing it to the 'run' command.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return configValidate()
		},
	}
)

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configTemplateCmd)
	configCmd.AddCommand(configValidateCmd)
	configValidateCmd.Flags().StringVarP(&configFilePath, "config", "c", "", "Path to the configuration file to validate")
	if err := configValidateCmd.MarkFlagRequired("config"); err != nil {
		klog.V(3).ErrorS(err, "failed to mark 'config' flag as required")
	}
}

func configTemplate() error {
	schemas, err := allOptionsSchemas()
	if err != nil {
		return fmt.Errorf("failed to get all options schemas: %w", err)
	}

	// suites with empty configurable options are excluded in the template
	for suiteName, schema := range schemas {
		if len(schema) == 0 {
			delete(schemas, suiteName)
		}
	}

	y, err := yaml.Dump(schemas, yaml.WithIndent(2))
	if err != nil {
		return fmt.Errorf("failed to marshal schema to YAML: %w", err)
	}

	if _, err := fmt.Fprintf(os.Stdout, "%s", string(y)); err != nil {
		return err
	}
	return nil
}

func configValidate() error {
	allSchemas, err := allOptionsSchemas()
	if err != nil {
		return fmt.Errorf("failed to get all options schemas: %w", err)
	}

	viper.SetConfigFile(configFilePath)
	viper.SetConfigType("yaml")
	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("failed to read configuration file %s: %w", configFilePath, err)
	}

	var userConfigs map[string]suites.Options
	if err := viper.Unmarshal(&userConfigs); err != nil {
		return fmt.Errorf("failed to unmarshal configuration file %s: %w", configFilePath, err)
	}

	var errs error
	for suiteName, userConfig := range userConfigs {
		optionsSchema, exists := allSchemas[suiteName]
		if !exists {
			errs = errors.Join(errs, fmt.Errorf("unknown suite %q in configuration file %s", suiteName, configFilePath))
			continue
		}

		var validKey bool
		for userKey := range userConfig {
			validKey = false
			for schemaKey := range optionsSchema {
				if strings.EqualFold(userKey, schemaKey) {
					validKey = true
					break
				}
			}
			if !validKey {
				errs = errors.Join(errs, fmt.Errorf("unknown key %q for section %q in configuration file %s", userKey, suiteName, configFilePath))
			}
		}
	}

	if errs != nil {
		return errs
	}
	fmt.Printf("✓ configuration file %s is valid\n", configFilePath)
	return nil
}

func allOptionsSchemas() (map[string]suites.Options, error) {
	var (
		schemas = map[string]suites.Options{}
		errs    error
	)
	for _, suite := range suites.All() {
		schema, err := suite.OptionsSchema()
		if err != nil {
			errs = errors.Join(errs, fmt.Errorf("failed to get options schema for suite %q: %w", suite.Name(), err))
			continue
		}
		schemas[suite.Name()] = schema
	}

	global, err := options.GlobalSuiteOptions()
	if err != nil {
		errs = errors.Join(errs, fmt.Errorf("failed to get global options schema: %w", err))
	}
	schemas["global"] = global

	return schemas, errs
}
