package tui

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/sries74/cc-set-tui/internal/config"
	"github.com/sries74/cc-set-tui/internal/symlink"
)

type settingsState int

const (
	sStateList settingsState = iota
	sStatePickTemplate
	sStateEnterFilename
	sStateConfirmDelete
)

type editorDoneMsg struct{ err error }

type SettingsModel struct {
	cfg            *config.Config
	files          []string
	cursor         int
	active         string
	state          settingsState
	templates      []string
	tmplCursor     int
	chosenTemplate string
	filenameInput  textinput.Model
	deleteTarget   string
	statusMsg      string
	errMsg         string
}

func NewSettingsModel(cfg *config.Config) SettingsModel {
	m := SettingsModel{cfg: cfg}
	m.refresh()
	return m
}

func (m *SettingsModel) refresh() {
	m.active = symlink.ReadActive(m.cfg.ExpandedSymlinkTarget())
	m.files = listJSONFiles(m.cfg.ExpandedSettingsDir())
	if m.cursor >= len(m.files) && len(m.files) > 0 {
		m.cursor = len(m.files) - 1
	}
}

func listJSONFiles(dir string) []string {
	entries, _ := os.ReadDir(dir)
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			out = append(out, e.Name())
		}
	}
	return out
}

func (m SettingsModel) Init() tea.Cmd { return nil }

func (m SettingsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case editorDoneMsg:
		m.refresh()
		m.state = sStateList
		if msg.err != nil {
			m.errMsg = errorStyle.Render("Editor error: " + msg.err.Error())
		}
		return m, nil

	case tea.KeyMsg:
		switch m.state {
		case sStateList:
			return m.updateList(msg)
		case sStatePickTemplate:
			return m.updatePickTemplate(msg)
		case sStateEnterFilename:
			return m.updateEnterFilename(msg)
		case sStateConfirmDelete:
			return m.updateConfirmDelete(msg)
		}
	}

	if m.state == sStateEnterFilename {
		var cmd tea.Cmd
		m.filenameInput, cmd = m.filenameInput.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m SettingsModel) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		return m, switchTo(screenMenu)
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.files)-1 {
			m.cursor++
		}
	case "a", "enter":
		if len(m.files) == 0 {
			m.errMsg = errorStyle.Render("No files to activate.")
			return m, nil
		}
		return m.activate()
	case "e":
		if len(m.files) == 0 {
			break
		}
		return m.openEditor(filepath.Join(m.cfg.ExpandedSettingsDir(), m.files[m.cursor]))
	case "d":
		if len(m.files) == 0 {
			break
		}
		m.deleteTarget = m.files[m.cursor]
		m.state = sStateConfirmDelete
		m.errMsg = ""
	case "n":
		m.state = sStatePickTemplate
		m.templates = listBuiltinTemplates()
		m.tmplCursor = 0
		m.errMsg = ""
	}
	return m, nil
}

func (m SettingsModel) activate() (SettingsModel, tea.Cmd) {
	src := filepath.Join(m.cfg.ExpandedSettingsDir(), m.files[m.cursor])
	target := m.cfg.ExpandedSymlinkTarget()
	if err := symlink.Activate(src, target); err != nil {
		m.errMsg = errorStyle.Render("Activate failed: " + err.Error())
		return m, nil
	}
	m.refresh()
	m.statusMsg = statusOkStyle.Render("★ Activated " + m.files[m.cursor])
	return m, nil
}

func (m SettingsModel) openEditor(path string) (SettingsModel, tea.Cmd) {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "nano"
	}
	m.statusMsg = ""
	m.errMsg = ""
	return m, tea.ExecProcess(exec.Command(editor, path), func(err error) tea.Msg {
		return editorDoneMsg{err: err}
	})
}

func (m SettingsModel) updatePickTemplate(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.state = sStateList
	case "up", "k":
		if m.tmplCursor > 0 {
			m.tmplCursor--
		}
	case "down", "j":
		if m.tmplCursor < len(m.templates)-1 {
			m.tmplCursor++
		}
	case "enter":
		m.chosenTemplate = m.templates[m.tmplCursor]
		ti := textinput.New()
		ti.Placeholder = "my-settings.json"
		ti.CharLimit = 128
		ti.Width = 40
		ti.Focus()
		m.filenameInput = ti
		m.state = sStateEnterFilename
	}
	return m, nil
}

func (m SettingsModel) updateEnterFilename(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.state = sStateList
		return m, nil
	case "enter":
		name := m.filenameInput.Value()
		if name == "" {
			m.errMsg = errorStyle.Render("Filename cannot be empty.")
			return m, nil
		}
		if !strings.HasSuffix(name, ".json") {
			name += ".json"
		}
		dest := filepath.Join(m.cfg.ExpandedSettingsDir(), name)
		if err := os.MkdirAll(m.cfg.ExpandedSettingsDir(), 0o755); err != nil {
			m.errMsg = errorStyle.Render("Cannot create settings dir: " + err.Error())
			m.state = sStateList
			return m, nil
		}
		if err := copyTemplate(m.chosenTemplate, dest); err != nil {
			m.errMsg = errorStyle.Render("Copy failed: " + err.Error())
			m.state = sStateList
			return m, nil
		}
		m.refresh()
		m.state = sStateList
		return m.openEditor(dest)
	}
	var cmd tea.Cmd
	m.filenameInput, cmd = m.filenameInput.Update(msg)
	return m, cmd
}

func (m SettingsModel) updateConfirmDelete(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		path := filepath.Join(m.cfg.ExpandedSettingsDir(), m.deleteTarget)
		if err := symlink.Remove(path); err != nil {
			m.errMsg = errorStyle.Render("Delete failed: " + err.Error())
		} else {
			m.statusMsg = statusOkStyle.Render("Deleted " + m.deleteTarget)
		}
		m.refresh()
		m.state = sStateList
	case "n", "N", "esc":
		m.state = sStateList
	}
	return m, nil
}

func copyTemplate(name, dest string) error {
	data, err := fs.ReadFile(TemplatesFS, "templates/"+name)
	if err != nil {
		return err
	}
	return os.WriteFile(dest, data, 0o644)
}

func listBuiltinTemplates() []string {
	entries, _ := fs.ReadDir(TemplatesFS, "templates")
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			out = append(out, e.Name())
		}
	}
	return out
}

func (m SettingsModel) View() string {
	var sb strings.Builder

	switch m.state {
	case sStatePickTemplate:
		sb.WriteString(titleStyle.Render("Pick a Template") + "\n\n")
		for i, t := range m.templates {
			if i == m.tmplCursor {
				sb.WriteString(selectedStyle.Render("▶ "+t) + "\n")
			} else {
				sb.WriteString("  " + t + "\n")
			}
		}
		sb.WriteString("\n" + dimStyle.Render("[↑↓] navigate  [Enter] select  [Esc] back"))
		return boxStyle.Render(sb.String())

	case sStateEnterFilename:
		sb.WriteString(titleStyle.Render("New File from Template: "+m.chosenTemplate) + "\n\n")
		sb.WriteString(labelStyle.Render("Filename:") + "\n")
		sb.WriteString(m.filenameInput.View() + "\n\n")
		sb.WriteString(dimStyle.Render("[Enter] create  [Esc] back"))
		if m.errMsg != "" {
			sb.WriteString("\n" + m.errMsg)
		}
		return boxStyle.Render(sb.String())

	case sStateConfirmDelete:
		sb.WriteString(titleStyle.Render("Confirm Delete") + "\n\n")
		sb.WriteString(fmt.Sprintf("Delete %q? ", m.deleteTarget))
		sb.WriteString(dimStyle.Render("[y] yes  [n] no"))
		return boxStyle.Render(sb.String())
	}

	// sStateList
	sb.WriteString(titleStyle.Render("Manage Settings Files") + "\n\n")
	dir := m.cfg.ExpandedSettingsDir()
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		sb.WriteString(errorStyle.Render("Settings dir does not exist: "+dir) + "\n")
		sb.WriteString(dimStyle.Render("Go to Configure Directories to set it up.") + "\n")
	} else if len(m.files) == 0 {
		sb.WriteString(dimStyle.Render("No .json files found in "+dir) + "\n")
	} else {
		for i, f := range m.files {
			marker := "  "
			if f == m.active {
				marker = "★ "
			}
			line := marker + f
			if i == m.cursor {
				sb.WriteString(selectedStyle.Render("▶ "+line) + "\n")
			} else {
				sb.WriteString("  " + line + "\n")
			}
		}
	}

	sb.WriteString("\n" + dimStyle.Render("[↑↓] navigate  [a] activate  [e] edit  [d] delete  [n] new  [Esc] back") + "\n")
	if m.statusMsg != "" {
		sb.WriteString(m.statusMsg + "\n")
	}
	if m.errMsg != "" {
		sb.WriteString(m.errMsg + "\n")
	}
	return boxStyle.Render(sb.String())
}
