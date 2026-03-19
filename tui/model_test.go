package tui

import (
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/jarlex/gommander/plan"
	"github.com/jarlex/gommander/report"
)

func TestModelTransitions(t *testing.T) {
	// Create mock model
	loadMock := func(folder string) (*plan.Plan, error) {
		return &plan.Plan{Name: "Mock Plan"}, nil
	}
	m := NewModel(".", loadMock)

	// Initial State
	if m.state != StateSelecting {
		t.Errorf("Expected StateSelecting, got %v", m.state)
	}

	// Transition to Running
	mockPlan := &plan.Plan{Name: "Mock"}
	msgSelected := MsgPlanSelected{
		PlanFolder: "mock-folder",
		Plan:       mockPlan,
	}
	mNext, _ := m.Update(msgSelected)
	mUpdated := mNext.(*Model)
	if mUpdated.state != StateRunning {
		t.Errorf("Expected StateRunning after selection, got %v", mUpdated.state)
	}

	// Receive a RequestResult
	msgResult := MsgRequestResult{
		Result: report.RequestResult{
			StepName:   "Step1",
			Duration:   100 * time.Millisecond,
			StatusCode: 200,
		},
	}
	mNext, _ = mUpdated.Update(msgResult)
	mUpdated = mNext.(*Model)
	if mUpdated.progCount != 1 {
		t.Errorf("Expected progress to be 1, got %d", mUpdated.progCount)
	}
	if len(mUpdated.logs) != 1 {
		t.Errorf("Expected 1 log entry, got %d", len(mUpdated.logs))
	}

	// Transition to Done
	mockResult := &report.PlanResult{Name: "Mock Result"}
	msgFinished := MsgPlanFinished{
		Result: mockResult,
		Err:    nil,
	}
	mNext, _ = mUpdated.Update(msgFinished)
	mUpdated = mNext.(*Model)
	if mUpdated.state != StateDone {
		t.Errorf("Expected StateDone after finish, got %v", mUpdated.state)
	}
	if mUpdated.planResult != mockResult {
		t.Errorf("Expected plan result to be stored")
	}
}

func TestModelUpdateCursorChange(t *testing.T) {
	loadCount := 0
	loadMock := func(folder string) (*plan.Plan, error) {
		loadCount++
		return &plan.Plan{Name: "Mock Plan"}, nil
	}
	m := NewModel(".", loadMock)
	m.ready = true
	m.list.SetItems([]list.Item{
		planItem{title: "Item 1", folder: "folder1"},
		planItem{title: "Item 2", folder: "folder2"},
	})
	m.list.SetHeight(100)
	m.list.SetWidth(100)

	// initial load because list is set up
	m.updatePreview()
	initialLoads := loadCount

	// Send s key
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}}
	mNext, _ := m.Update(msg)
	mUpdated := mNext.(*Model)

	if mUpdated.list.Index() != 1 {
		t.Errorf("Expected index 1, got %d", mUpdated.list.Index())
	}

	if loadCount <= initialLoads {
		t.Errorf("Expected loadMock to be called on cursor change")
	}
}
