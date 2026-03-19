package command

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jarlex/gommander/plan"
	"github.com/jarlex/gommander/tui"
	"github.com/spf13/cobra"
)

var plansDir string

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Launch the interactive Terminal UI",
	RunE: func(cmd *cobra.Command, args []string) error {
		loadPlanFn := func(folder string) (*plan.Plan, error) {
			conf, err := Read(folder)
			if err != nil {
				return nil, err
			}
			return conf.Plan, nil
		}

		m := tui.NewModel(plansDir, loadPlanFn)
		p := tea.NewProgram(m, tea.WithAltScreen())

		if _, err := p.Run(); err != nil {
			return fmt.Errorf("error running tui: %w", err)
		}

		return nil
	},
}

func init() {
	tuiCmd.Flags().StringVar(&plansDir, "plans-dir", ".", "base directory to scan for plans")
	rootCmd.AddCommand(tuiCmd)
}
