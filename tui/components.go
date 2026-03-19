package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m *Model) selectingView() string {
	var left string
	if m.err != nil {
		errStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
		left = m.list.View() + "\n" + errStyle.Render(fmt.Sprintf("Error: %v", m.err))
	} else {
		left = m.list.View()
	}

	if !m.ready {
		return left
	}

	previewTitle := lipgloss.NewStyle().Bold(true).Render("Plan Preview")
	previewContent := m.preview.View()
	right := lipgloss.JoinVertical(lipgloss.Left, previewTitle, previewContent)
	
	return lipgloss.JoinHorizontal(lipgloss.Top, left, lipgloss.NewStyle().MarginLeft(4).Render(right))
}

func (m *Model) runningView() string {
	b := strings.Builder{}
	b.WriteString(lipgloss.NewStyle().Bold(true).Render(fmt.Sprintf("%s Running Plan: %s", m.spinner.View(), m.selectedPlan)))
	b.WriteString("\n\n")

	b.WriteString(m.progress.ViewAs(float64(m.progCount) / float64(m.totalReqs)))
	b.WriteString(fmt.Sprintf("\nRequests Completed: %d / %d\n\n", m.progCount, m.totalReqs))

	b.WriteString(lipgloss.NewStyle().Underline(true).Render("Recent Activity:"))
	b.WriteString("\n")
	for _, l := range m.logs {
		b.WriteString(l + "\n")
	}

	b.WriteString("\nPress ctrl+c to cancel.")
	return b.String()
}

func (m *Model) doneView() string {
	if m.err != nil {
		return fmt.Sprintf("Execution Failed: %v\n\nPress q to quit.", m.err)
	}

	b := strings.Builder{}
	b.WriteString(lipgloss.NewStyle().Bold(true).Render(fmt.Sprintf("Plan Finished: %s", m.selectedPlan)))
	b.WriteString("\n\n")

	m.planResult.Summary()
	b.WriteString(fmt.Sprintf("Total Requests: %d\n", m.planResult.Total))
	b.WriteString(fmt.Sprintf("Passed:         %d\n", m.planResult.Passed))
	b.WriteString(fmt.Sprintf("Failed:         %d\n", m.planResult.Failed))
	b.WriteString(fmt.Sprintf("Duration:       %v\n", m.planResult.Duration))

	b.WriteString("\nPress q to quit.")
	return b.String()
}
