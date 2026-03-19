package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/jarlex/gommander/plan"
)

func TestSelectingView(t *testing.T) {
	loadMock := func(folder string) (*plan.Plan, error) {
		return &plan.Plan{Name: "Mock Plan"}, nil
	}
	m := NewModel(".", loadMock)
	m.ready = true
	m.preview = viewport.New(10, 10)
	m.list = list.New([]list.Item{
		planItem{title: "Test Plan", description: "test folder", folder: "test"},
	}, list.NewDefaultDelegate(), 100, 100)

	viewStr := m.selectingView()

	if !strings.Contains(viewStr, "Plan Preview") {
		t.Errorf("selectingView missing 'Plan Preview' title")
	}
	if !strings.Contains(viewStr, "Test Plan") {
		t.Errorf("selectingView missing list item 'Test Plan', got:\n%s", viewStr)
	}
}

func TestRunningView(t *testing.T) {
	loadMock := func(folder string) (*plan.Plan, error) {
		return &plan.Plan{Name: "Mock Plan"}, nil
	}
	m := NewModel(".", loadMock)
	m.state = StateRunning
	m.selectedPlan = "mock-plan-folder"
	m.totalReqs = 10
	m.progCount = 5
	m.spinner = spinner.New()
	m.spinner.Spinner = spinner.Dot
	m.progress = progress.New()

	m.logs = []string{"✅ Step1 test req:1 | 100ms", "❌ Step1 test req:2 | 10ms"}

	viewStr := m.runningView()

	if !strings.Contains(viewStr, "Running Plan: mock-plan-folder") {
		t.Errorf("runningView missing plan name, got:\n%s", viewStr)
	}
	if !strings.Contains(viewStr, "Requests Completed: 5 / 10") {
		t.Errorf("runningView missing correct progress count, got:\n%s", viewStr)
	}
	if !strings.Contains(viewStr, "✅ Step1 test req:1 | 100ms") {
		t.Errorf("runningView missing log entry, got:\n%s", viewStr)
	}
}
