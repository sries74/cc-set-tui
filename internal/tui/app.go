package tui

import (
	"io/fs"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/sries74/cc-set-tui/internal/config"
)

// TemplatesFS holds the embedded templates filesystem.
// It is set by the caller (main) before creating the app.
var TemplatesFS fs.FS

// switchScreenMsg is sent by any screen to request a screen change.
type switchScreenMsg int

const (
	screenMenu switchScreenMsg = iota
	screenConfigure
	screenSettings
	screenTemplates
)

// AppModel is the root Bubble Tea model. It holds the current screen.
type AppModel struct {
	cfg     *config.Config
	current tea.Model
}

func NewApp(cfg *config.Config) AppModel {
	return AppModel{
		cfg:     cfg,
		current: NewMenuModel(cfg),
	}
}

func (m AppModel) Init() tea.Cmd {
	return m.current.Init()
}

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case switchScreenMsg:
		switch msg {
		case screenMenu:
			m.current = NewMenuModel(m.cfg)
		case screenConfigure:
			m.current = NewConfigureModel(m.cfg)
		case screenSettings:
			m.current = NewSettingsModel(m.cfg)
		case screenTemplates:
			m.current = NewTemplatesModel(m.cfg)
		}
		return m, m.current.Init()
	}

	var cmd tea.Cmd
	m.current, cmd = m.current.Update(msg)
	return m, cmd
}

func (m AppModel) View() string {
	return m.current.View()
}
