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

type templatesState int

const (
	tStateList templatesState = iota
	tStateEnterName
	tStateConfirmDelete
)

type templateEntry struct {
	name    string
	path    string
	builtin bool
}

type TemplatesModel struct {
	cfg          *config.Config
	entries      []templateEntry
	cursor       int
	state        templatesState
	nameInput    textinput.Model
	deleteTarget templateEntry
	statusMsg    string
	errMsg       string
}

func NewTemplatesModel(cfg *config.Config) TemplatesModel {
	m := TemplatesModel{cfg: cfg}
	m.refresh()
	return m
}

func userTemplatesDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "cc-set-tui", "templates")
}

func (m *TemplatesModel) refresh() {
	m.entries = nil

	builtins, _ := fs.ReadDir(TemplatesFS, "templates")
	for _, e := range builtins {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			m.entries = append(m.entries, templateEntry{name: e.Name(), builtin: true})
		}
	}

	dir := userTemplatesDir()
	userFiles, _ := os.ReadDir(dir)
	for _, e := range userFiles {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			m.entries = append(m.entries, templateEntry{
				name:    e.Name(),
				path:    filepath.Join(dir, e.Name()),
				builtin: false,
			})
		}
	}

	if m.cursor >= len(m.entries) && len(m.entries) > 0 {
		m.cursor = len(m.entries) - 1
	}
}

func (m TemplatesModel) Init() tea.Cmd { return nil }

func (m TemplatesModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case editorDoneMsg:
		m.refresh()
		m.state = tStateList
		if msg.err != nil {
			m.errMsg = errorStyle.Render("Editor error: " + msg.err.Error())
		}
		return m, nil

	case tea.KeyMsg:
		switch m.state {
		case tStateList:
			return m.updateList(msg)
		case tStateEnterName:
			return m.updateEnterName(msg)
		case tStateConfirmDelete:
			return m.updateConfirmDelete(msg)
		}
	}

	if m.state == tStateEnterName {
		var cmd tea.Cmd
		m.nameInput, cmd = m.nameInput.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m TemplatesModel) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		return m, switchTo(screenMenu)
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.entries)-1 {
			m.cursor++
		}
	case "e", "enter":
		if len(m.entries) == 0 {
			break
		}
		return m.editEntry(m.entries[m.cursor])
	case "n":
		ti := textinput.New()
		ti.Placeholder = "my-template.json"
		ti.CharLimit = 128
		ti.Width = 40
		ti.Focus()
		m.nameInput = ti
		m.state = tStateEnterName
		m.errMsg = ""
	case "d":
		if len(m.entries) == 0 {
			break
		}
		e := m.entries[m.cursor]
		if e.builtin {
			m.errMsg = errorStyle.Render("Cannot delete built-in templates.")
			break
		}
		m.deleteTarget = e
		m.state = tStateConfirmDelete
	}
	return m, nil
}

func (m TemplatesModel) editEntry(e templateEntry) (TemplatesModel, tea.Cmd) {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "nano"
	}
	path := e.path
	if e.builtin {
		dir := userTemplatesDir()
		os.MkdirAll(dir, 0o755)
		dest := filepath.Join(dir, e.name)
		data, err := fs.ReadFile(TemplatesFS, "templates/"+e.name)
		if err != nil {
			m.errMsg = errorStyle.Render("Read template: " + err.Error())
			return m, nil
		}
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			m.errMsg = errorStyle.Render("Copy template: " + err.Error())
			return m, nil
		}
		path = dest
	}
	m.errMsg = ""
	m.statusMsg = ""
	return m, tea.ExecProcess(exec.Command(editor, path), func(err error) tea.Msg {
		return editorDoneMsg{err: err}
	})
}

func (m TemplatesModel) updateEnterName(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.state = tStateList
		return m, nil
	case "enter":
		name := m.nameInput.Value()
		if name == "" {
			m.errMsg = errorStyle.Render("Name cannot be empty.")
			return m, nil
		}
		if !strings.HasSuffix(name, ".json") {
			name += ".json"
		}
		dir := userTemplatesDir()
		if err := os.MkdirAll(dir, 0o755); err != nil {
			m.errMsg = errorStyle.Render("Cannot create templates dir: " + err.Error())
			m.state = tStateList
			return m, nil
		}
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("{}\n"), 0o644); err != nil {
			m.errMsg = errorStyle.Render("Create file: " + err.Error())
			m.state = tStateList
			return m, nil
		}
		m.refresh()
		m.state = tStateList
		editor := os.Getenv("EDITOR")
		if editor == "" {
			editor = "nano"
		}
		return m, tea.ExecProcess(exec.Command(editor, path), func(err error) tea.Msg {
			return editorDoneMsg{err: err}
		})
	}
	var cmd tea.Cmd
	m.nameInput, cmd = m.nameInput.Update(msg)
	return m, cmd
}

func (m TemplatesModel) updateConfirmDelete(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		if err := symlink.Remove(m.deleteTarget.path); err != nil {
			m.errMsg = errorStyle.Render("Delete failed: " + err.Error())
		} else {
			m.statusMsg = statusOkStyle.Render("Deleted " + m.deleteTarget.name)
		}
		m.refresh()
		m.state = tStateList
	case "n", "N", "esc":
		m.state = tStateList
	}
	return m, nil
}

func (m TemplatesModel) View() string {
	var sb strings.Builder

	switch m.state {
	case tStateEnterName:
		sb.WriteString(titleStyle.Render("New Template") + "\n\n")
		sb.WriteString(labelStyle.Render("Filename:") + "\n")
		sb.WriteString(m.nameInput.View() + "\n\n")
		sb.WriteString(dimStyle.Render("[Enter] create  [Esc] back"))
		if m.errMsg != "" {
			sb.WriteString("\n" + m.errMsg)
		}
		return boxStyle.Render(sb.String())

	case tStateConfirmDelete:
		sb.WriteString(titleStyle.Render("Confirm Delete") + "\n\n")
		sb.WriteString(fmt.Sprintf("Delete %q? ", m.deleteTarget.name))
		sb.WriteString(dimStyle.Render("[y] yes  [n] no"))
		return boxStyle.Render(sb.String())
	}

	// tStateList
	sb.WriteString(titleStyle.Render("Manage Templates") + "\n\n")

	if len(m.entries) == 0 {
		sb.WriteString(dimStyle.Render("No templates found.") + "\n")
	} else {
		for i, e := range m.entries {
			label := e.name
			if e.builtin {
				label += dimStyle.Render(" [built-in]")
			}
			if i == m.cursor {
				sb.WriteString(selectedStyle.Render("▶ "+label) + "\n")
			} else {
				sb.WriteString("  " + label + "\n")
			}
		}
	}

	sb.WriteString("\n" + dimStyle.Render("[↑↓] navigate  [e] edit  [n] new  [d] delete (user only)  [Esc] back") + "\n")
	if m.statusMsg != "" {
		sb.WriteString(m.statusMsg + "\n")
	}
	if m.errMsg != "" {
		sb.WriteString(m.errMsg + "\n")
	}
	return boxStyle.Render(sb.String())
}
