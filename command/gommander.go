package command

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// Version is the current application version.
// Updated via .version file or -ldflags at build time.
var Version = "0.2.0"

var cfgFile string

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

		return cnf.Plan.Execute(cmd.Context())
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func initConfig(_ *cobra.Command, _ []string) error {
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
	rootCmd.PersistentPreRunE = initConfig
}
