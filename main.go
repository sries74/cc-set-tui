package main

import (
	"embed"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/sries74/cc-set-tui/internal/config"
	"github.com/sries74/cc-set-tui/internal/tui"
)

//go:embed templates
var templatesFS embed.FS

func main() {
	tui.TemplatesFS = templatesFS

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
		os.Exit(1)
	}

	app := tui.NewApp(cfg)
	p := tea.NewProgram(app, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error running app: %v\n", err)
		os.Exit(1)
	}
}
