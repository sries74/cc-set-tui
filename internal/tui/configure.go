package tui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/sries74/cc-set-tui/internal/config"
)

type ConfigureModel struct {
	cfg     *config.Config
	inputs  [2]textinput.Model
	focused int
	status  string
}

func NewConfigureModel(cfg *config.Config) ConfigureModel {
	ti0 := textinput.New()
	ti0.Placeholder = "~/claude-settings"
	ti0.SetValue(cfg.SettingsDir)
	ti0.CharLimit = 256
	ti0.Width = 50
	ti0.Focus()

	ti1 := textinput.New()
	ti1.Placeholder = "~/.claude/settings.local.json"
	ti1.SetValue(cfg.SymlinkTarget)
	ti1.CharLimit = 256
	ti1.Width = 50

	return ConfigureModel{
		cfg:    cfg,
		inputs: [2]textinput.Model{ti0, ti1},
	}
}

func (m ConfigureModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m ConfigureModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			return m, switchTo(screenMenu)
		case "tab":
			m.inputs[m.focused].Blur()
			m.focused = (m.focused + 1) % 2
			return m, m.inputs[m.focused].Focus()
		case "shift+tab":
			m.inputs[m.focused].Blur()
			m.focused = (m.focused + len(m.inputs) - 1) % len(m.inputs)
			return m, m.inputs[m.focused].Focus()
		case "ctrl+s":
			return m.save()
		case "enter":
			if m.focused == 1 {
				return m.save()
			}
			m.inputs[m.focused].Blur()
			m.focused = 1
			return m, m.inputs[m.focused].Focus()
		}
	}

	var cmd tea.Cmd
	m.inputs[m.focused], cmd = m.inputs[m.focused].Update(msg)
	return m, cmd
}

func (m ConfigureModel) save() (ConfigureModel, tea.Cmd) {
	m.cfg.SettingsDir = m.inputs[0].Value()
	m.cfg.SymlinkTarget = m.inputs[1].Value()
	if err := m.cfg.Save(); err != nil {
		m.status = errorStyle.Render("Save failed: " + err.Error())
		return m, nil
	}
	dir := m.cfg.ExpandedSettingsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		m.status = errorStyle.Render(fmt.Sprintf("Cannot create %s: %v", dir, err))
		return m, nil
	}
	m.status = statusOkStyle.Render("Saved.")
	return m, nil
}

func (m ConfigureModel) View() string {
	var sb strings.Builder
	sb.WriteString(titleStyle.Render("Configure Directories") + "\n\n")
	sb.WriteString(labelStyle.Render("Settings directory:") + "\n")
	sb.WriteString(m.inputs[0].View() + "\n\n")
	sb.WriteString(labelStyle.Render("Symlink target:") + "\n")
	sb.WriteString(m.inputs[1].View() + "\n\n")
	sb.WriteString(dimStyle.Render("[Tab] switch field  [Enter/Ctrl+S] save  [Esc] back") + "\n")
	if m.status != "" {
		sb.WriteString("\n" + m.status + "\n")
	}
	return boxStyle.Render(sb.String())
}
