package models

import (
	"fmt"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	mockgen_models "github.com/FournyP/deepsearch-mockgen-cli/src/mockgen/models"
)

type progressUpdateMsg mockgen_models.ProgressUpdate

type progressDoneMsg struct{}

type ProgressModel struct {
	bar     progress.Model
	total   int
	done    int
	current string
	lines   []string
	updates <-chan mockgen_models.ProgressUpdate
}

func NewProgressModel(total int, updates <-chan mockgen_models.ProgressUpdate) ProgressModel {
	return ProgressModel{
		bar:     progress.New(progress.WithDefaultBlend()),
		total:   total,
		updates: updates,
	}
}

func (m ProgressModel) Init() tea.Cmd {
	return m.listen()
}

func (m ProgressModel) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch typed := message.(type) {
	case progress.FrameMsg:
		var command tea.Cmd
		m.bar, command = m.bar.Update(typed)
		if m.done >= m.total && !m.bar.IsAnimating() {
			return m, tea.Quit
		}
		return m, command
	case progressUpdateMsg:
		update := mockgen_models.ProgressUpdate(typed)
		m.done++
		m.current = update.Name
		if update.Err != nil {
			m.lines = append(m.lines, fmt.Sprintf("%s (%s): failed (%v)", update.Name, update.SourcePath, update.Err))
		}
		animation := (&m.bar).SetPercent(float64(m.done) / float64(m.total))
		return m, tea.Batch(animation, m.listen())
	case progressDoneMsg:
		if m.bar.IsAnimating() {
			return m, nil
		}
		return m, tea.Quit
	}

	return m, nil
}

func (m ProgressModel) View() tea.View {
	view := "Generating mocks...\n\n" + m.bar.View() + "\n\n"
	if m.current != "" {
		view += fmt.Sprintf("Current: %s\n\n", m.current)
	}
	for _, line := range m.lines {
		view += line + "\n"
	}
	return tea.NewView(view)
}

func (m ProgressModel) listen() tea.Cmd {
	return func() tea.Msg {
		for update := range m.updates {
			return progressUpdateMsg(update)
		}
		return progressDoneMsg{}
	}
}
