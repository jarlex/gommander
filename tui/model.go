package tui

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jarlex/gommander/plan"
	"github.com/jarlex/gommander/report"
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

type State int

const (
	StateSelecting State = iota
	StateRunning
	StateDone
)

type MsgPlanSelected struct {
	PlanFolder string
	Plan       *plan.Plan
}

type MsgRequestResult struct {
	Result report.RequestResult
}

type MsgPlanFinished struct {
	Result *report.PlanResult
	Err    error
}

type planItem struct {
	title       string
	description string
	folder      string
}

func (i planItem) Title() string       { return i.title }
func (i planItem) Description() string { return i.description }
func (i planItem) FilterValue() string { return i.title }

type Model struct {
	state State

	// Selecting View
	list     list.Model
	preview  viewport.Model
	spinner  spinner.Model
	progress progress.Model
	ready    bool
	err      error

	// Running View
	selectedPlan string
	progCount    int
	totalReqs    int
	logs         []string

	// Done View
	planResult *report.PlanResult

	// Execution
	ctx    context.Context
	cancel context.CancelFunc

	loadPlan func(string) (*plan.Plan, error)
	resultCh chan report.RequestResult
	finishCh chan MsgPlanFinished
}

func NewModel(baseDir string, load func(string) (*plan.Plan, error)) *Model {
	m := &Model{
		state:    StateSelecting,
		logs:     make([]string, 0),
		loadPlan: load,
		resultCh: make(chan report.RequestResult, 100),
		finishCh: make(chan MsgPlanFinished, 1),
	}

	items := scanForPlans(baseDir)
	delegate := list.NewDefaultDelegate()
	m.list = list.New(items, delegate, 0, 0)
	m.list.Title = "Select a Test Plan"
	m.list.KeyMap.CursorUp.SetKeys("w")
	m.list.KeyMap.CursorDown.SetKeys("s")
	m.list.KeyMap.CursorUp.SetHelp("w", "up")
	m.list.KeyMap.CursorDown.SetHelp("s", "down")

	m.spinner = spinner.New()
	m.spinner.Spinner = spinner.Dot
	m.spinner.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	m.progress = progress.New(progress.WithDefaultGradient())

	m.ctx, m.cancel = context.WithCancel(context.Background())
	return m
}

func (m *Model) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" || msg.String() == "q" {
			if m.cancel != nil {
				m.cancel()
			}
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width/2-h, msg.Height-v)

		if !m.ready {
			m.preview = viewport.New(msg.Width/2-h, msg.Height-v)
			m.ready = true
			m.updatePreview()
		} else {
			m.preview.Width = msg.Width/2 - h
			m.preview.Height = msg.Height - v
		}
		m.progress.Width = msg.Width - h*2 - 4
		return m, nil

	case MsgPlanSelected:
		m.state = StateRunning
		m.selectedPlan = msg.PlanFolder
		m.totalReqs = 0
		for _, s := range msg.Plan.Steps {
			m.totalReqs += s.NumPetitions * len(s.Tasks)
		}
		if m.totalReqs == 0 {
			m.totalReqs = 1
		}

		go func() {
			res, err := msg.Plan.Execute(m.ctx, io.Discard, func(rr report.RequestResult) {
				m.resultCh <- rr
			})
			m.finishCh <- MsgPlanFinished{Result: res, Err: err}
		}()

		return m, tea.Batch(waitForResult(m.resultCh), waitForFinish(m.finishCh))

	case MsgRequestResult:
		m.progCount++
		res := msg.Result
		status := "✅"
		if !res.Passed() {
			status = "❌"
		}
		logLine := fmt.Sprintf("%s %s %s req:%d | %dms", status, res.StepName, res.RequestName, res.Petition, res.Duration.Milliseconds())
		m.logs = append(m.logs, logLine)
		if len(m.logs) > 15 {
			m.logs = m.logs[1:]
		}
		cmd := m.progress.SetPercent(float64(m.progCount) / float64(m.totalReqs))
		return m, tea.Batch(waitForResult(m.resultCh), cmd)

	case progress.FrameMsg:
		progressModel, cmd := m.progress.Update(msg)
		m.progress = progressModel.(progress.Model)
		return m, cmd

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case MsgPlanFinished:
		m.state = StateDone
		m.planResult = msg.Result
		m.err = msg.Err
		return m, nil
	}

	if m.state == StateSelecting {
		oldIndex := m.list.Index()
		var cmd tea.Cmd

		listMsg := msg
		previewMsg := msg

		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			isFiltering := m.list.FilterState() == list.Filtering

			if isFiltering {
				// Prevent viewport from scrolling when typing filter text (like 'u', 'd', 'j', 'k')
				if keyMsg.Type == tea.KeyRunes {
					previewMsg = nil
				}
			} else {
				// If not filtering, ensure viewport scroll keys don't interfere with list,
				// and list nav keys don't interfere with viewport.
				switch keyMsg.String() {
				case "up", "down", "pgup", "pgdown", "j", "k", "u", "d":
					// Let viewport handle arrows/paging/scrolling, don't pass to list
					listMsg = nil
				case "w", "s":
					// Let list handle w/s, don't pass to viewport
					previewMsg = nil
				}
			}
		}

		if listMsg != nil {
			m.list, cmd = m.list.Update(listMsg)
			cmds = append(cmds, cmd)
		}

		if m.list.Index() != oldIndex {
			m.updatePreview()
		}

		if previewMsg != nil {
			m.preview, cmd = m.preview.Update(previewMsg)
			cmds = append(cmds, cmd)
		}

		if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMsg.String() == "enter" {
			if i, ok := m.list.SelectedItem().(planItem); ok {
				p, err := m.loadPlan(i.folder)
				if err != nil {
					m.err = err
					return m, nil
				}
				return m, func() tea.Msg {
					return MsgPlanSelected{PlanFolder: i.folder, Plan: p}
				}
			}
		}
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) updatePreview() {
	if i, ok := m.list.SelectedItem().(planItem); ok {
		p, err := m.loadPlan(i.folder)
		if err != nil {
			m.err = err
			m.preview.SetContent(fmt.Sprintf("Error loading plan:\n%v", err))
		} else {
			m.err = nil
			content, _ := json.MarshalIndent(p, "", "  ")
			m.preview.SetContent(string(content))
		}
	}
}

func (m *Model) View() string {
	switch m.state {
	case StateSelecting:
		return docStyle.Render(m.selectingView())
	case StateRunning:
		return docStyle.Render(m.runningView())
	case StateDone:
		return docStyle.Render(m.doneView())
	}
	return ""
}

func scanForPlans(base string) []list.Item {
	var items []list.Item
	filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() && d.Name() == "plan.json" {
			folder := filepath.Dir(path)
			items = append(items, planItem{
				title:       filepath.Base(folder),
				description: folder,
				folder:      folder,
			})
		}
		return nil
	})
	return items
}

func waitForResult(ch <-chan report.RequestResult) tea.Cmd {
	return func() tea.Msg {
		res, ok := <-ch
		if !ok {
			return nil
		}
		return MsgRequestResult{Result: res}
	}
}

func waitForFinish(ch <-chan MsgPlanFinished) tea.Cmd {
	return func() tea.Msg {
		return <-ch
	}
}
