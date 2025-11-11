package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/log"
)

type Progress struct {
	program *tea.Program
	model   *progressModel
	ctx     context.Context
	cancel  context.CancelFunc
}

type progressModel struct {
	status   string
	spinner  []string
	frame    int
	finished bool
}

type tickMsg time.Time
type statusMsg string

func NewProgress() *Progress {
	ctx, cancel := context.WithCancel(context.Background())

	model := &progressModel{
		status:   "Starting...",
		spinner:  []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		frame:    0,
		finished: false,
	}

	program := tea.NewProgram(model)

	return &Progress{
		program: program,
		model:   model,
		ctx:     ctx,
		cancel:  cancel,
	}
}

func (p *Progress) Start() {
	if _, err := p.program.Run(); err != nil {
		log.Error("Error running progress UI", "error", err)
	}
}

func (p *Progress) Stop() {
	p.model.finished = true
	p.program.Send(statusMsg("Completed"))
	time.Sleep(300 * time.Millisecond)
	p.program.Quit()
	p.cancel()
	// Clear the screen to prevent overlap with terminal output
	fmt.Print("\033[2J\033[H")
}

func (p *Progress) UpdateStatus(status string) {
	if !p.model.finished {
		p.program.Send(statusMsg(status))
	}
}

func (m *progressModel) Init() tea.Cmd {
	return tea.Batch(
		m.tickCmd(),
	)
}

func (m *progressModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			m.finished = true
			return m, tea.Quit
		}
	case tickMsg:
		if !m.finished {
			m.frame = (m.frame + 1) % len(m.spinner)
			return m, m.tickCmd()
		}
	case statusMsg:
		m.status = string(msg)
		if strings.Contains(m.status, "Completed") {
			m.finished = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m *progressModel) View() string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("12")).
		Bold(true).
		Padding(1, 0)

	b.WriteString(titleStyle.Render("🔍 Flutter Security Analysis"))
	b.WriteString("\n\n")

	statusStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("10")).
		Padding(0, 1)

	spinnerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("12"))

	if m.finished {
		b.WriteString("✅ ")
	} else {
		b.WriteString(spinnerStyle.Render(m.spinner[m.frame]) + " ")
	}

	b.WriteString(statusStyle.Render(m.status))
	b.WriteString("\n\n")

	if !m.finished {
		instructionStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("8")).
			Italic(true)
		b.WriteString(instructionStyle.Render("Press Ctrl+C to cancel"))
	}

	borderStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("12")).
		Padding(1, 2).
		Width(60)

	return borderStyle.Render(b.String())
}

func (m *progressModel) tickCmd() tea.Cmd {
	return tea.Tick(time.Millisecond*100, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}
