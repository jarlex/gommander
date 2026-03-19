package command

import (
	"fmt"
	"os"
	"strings"

	"github.com/jarlex/gommander/gerrors"
	"github.com/jarlex/gommander/report"
	"github.com/spf13/cobra"
)

// Version is the current application version.
// Updated via .version file or -ldflags at build time.
var Version = "0.2.0"

var cfgFile string
var dryRun bool
var format string
var verbose bool
var quiet bool
var timeout string

var cnf *Config

func init() {
	// Read .version file if present, to allow file-based version management.
	if data, err := os.ReadFile(".version"); err == nil {
		if v := strings.TrimSpace(string(data)); v != "" {
			Version = v
		}
	}
	rootCmd.Version = Version
}

var rootCmd = &cobra.Command{
	Use:     "gommander",
	Version: "0.2.0",
	Short:   "root command of gommander",
	Long:    `This binary can make acceptance and stress tests`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if cnf == nil || cnf.Plan == nil {
			return fmt.Errorf("no plan loaded")
		}

		if verbose && quiet {
			return &gerrors.ValidationError{
				Message: "cannot use both --verbose and --quiet",
			}
		}

		if format != "table" && format != "json" {
			return &gerrors.ValidationError{
				Field:   "format",
				Message: "must be either 'table' or 'json'",
			}
		}

		if timeout != "" {
			cnf.Plan.Timeout = timeout
		}

		if dryRun {
			steps := len(cnf.Plan.Steps)
			var tasks, reqs int
			for _, s := range cnf.Plan.Steps {
				tasks += len(s.Tasks)
				for _, t := range s.Tasks {
					if t.Request != nil {
						reqs++
					}
				}
			}
			fmt.Printf("Plan Validated: %s\n", cnf.Plan.Name)
			fmt.Printf("Steps: %d, Tasks: %d, Requests: %d\n", steps, tasks, reqs)
			return nil
		}

		result, err := cnf.Plan.Execute(cmd.Context(), cmd.OutOrStdout(), nil)
		if result != nil {
			var r report.Reporter
			if format == "json" {
				r = &report.JSONReporter{}
			} else {
				r = &report.TableReporter{Verbose: verbose, Quiet: quiet}
			}
			if renderErr := r.Render(result, cmd.OutOrStdout()); renderErr != nil {
				return fmt.Errorf("failed to render report: %w", renderErr)
			}
		}

		return err
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func initConfig(cmd *cobra.Command, _ []string) error {
	if cmd.Name() == "tui" {
		return nil
	}
	configPath := cfgFile
	if configPath == "" {
		configPath = "plan"
	}

	conf, err := Read(configPath)
	if err != nil {
		return err
	}

	cnf = conf
	return nil
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file which contains a full test plan")
	rootCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "load and validate plan, print summary, and exit without executing")
	rootCmd.PersistentFlags().StringVar(&format, "format", "table", "output format: table or json")
	rootCmd.PersistentFlags().StringVar(&timeout, "timeout", "", "override plan timeout (e.g., '30s', '1m')")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "show detailed request output")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "show only summary output")
	rootCmd.PersistentPreRunE = initConfig
}
