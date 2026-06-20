package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/sries74/cc-set-tui/internal/config"
	"github.com/sries74/cc-set-tui/internal/symlink"
)

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	boxStyle      = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("63")).Padding(0, 2)
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	errorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	labelStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	statusOkStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("82"))
)

type MenuModel struct {
	cfg     *config.Config
	cursor  int
	choices []string
	active  string
}

func NewMenuModel(cfg *config.Config) MenuModel {
	return MenuModel{
		cfg:    cfg,
		cursor: 0,
		choices: []string{
			"1. Configure Directories",
			"2. Manage Settings File",
			"3. Manage Templates",
			"4. Exit",
		},
		active: symlink.ReadActive(cfg.ExpandedSymlinkTarget()),
	}
}

func (m MenuModel) Init() tea.Cmd { return nil }

func (m MenuModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "1":
			return m, switchTo(screenConfigure)
		case "2":
			return m, switchTo(screenSettings)
		case "3":
			return m, switchTo(screenTemplates)
		case "4", "q":
			return m, tea.Quit
		case "enter":
			switch m.cursor {
			case 0:
				return m, switchTo(screenConfigure)
			case 1:
				return m, switchTo(screenSettings)
			case 2:
				return m, switchTo(screenTemplates)
			case 3:
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

func (m MenuModel) View() string {
	var sb strings.Builder
	sb.WriteString(titleStyle.Render("cc-set-tui") + "\n")
	sb.WriteString(dimStyle.Render("Claude Code Settings Manager") + "\n\n")

	for i, choice := range m.choices {
		if i == m.cursor {
			sb.WriteString(selectedStyle.Render("▶ "+choice) + "\n")
		} else {
			sb.WriteString("  " + choice + "\n")
		}
	}

	sb.WriteString("\n")
	statusLine := fmt.Sprintf("Dir: %s  →  %s", m.cfg.SettingsDir, m.cfg.SymlinkTarget)
	sb.WriteString(dimStyle.Render(statusLine) + "\n")
	if m.active != "" {
		sb.WriteString(dimStyle.Render("Active: ★ "+m.active) + "\n")
	} else {
		sb.WriteString(dimStyle.Render("Active: none") + "\n")
	}

	return boxStyle.Render(sb.String())
}

// switchTo returns a Cmd that sends a switchScreenMsg.
func switchTo(s switchScreenMsg) tea.Cmd {
	return func() tea.Msg { return s }
}
