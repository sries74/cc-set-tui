# cc-set-tui — Design Spec
**Date:** 2026-06-19  
**Status:** Approved

---

## Overview

`cc-set-tui` is a Linux TUI app that manages Claude Code's `settings.local.json` file via symlinks. The user maintains a directory of named JSON settings files and switches between them by pointing a symlink at the active one. The TUI is built in Go using the Bubble Tea framework.

---

## Goals

- Let the user keep multiple Claude Code settings profiles (permissions, env vars) as versioned JSON files
- Activate any profile with a single keypress (creates/updates a symlink)
- Create new profiles from bundled templates or from scratch via `$EDITOR`
- Manage templates (view, edit, create, delete user templates)
- Persist user preferences (settings directory, symlink target path)
- Ship as a single compiled Linux binary with no runtime dependencies

---

## Architecture

### Tech stack
| Layer | Choice |
|-------|--------|
| Language | Go 1.21+ |
| TUI framework | [Bubble Tea](https://github.com/charmbracelet/bubbletea) |
| List/input components | [Bubbles](https://github.com/charmbracelet/bubbles) |
| Styling | [Lip Gloss](https://github.com/charmbracelet/lipgloss) |
| Form inputs | [Huh](https://github.com/charmbracelet/huh) |
| Template embedding | `//go:embed templates/*` |

### Project layout
```
cc-set-tui/
├── README.md
├── go.mod / go.sum
├── Makefile
├── install.sh
├── main.go                   # entry: loads config, runs tea.NewProgram()
├── internal/
│   ├── config/
│   │   └── config.go         # load/save ~/.config/cc-set-tui/config.json
│   ├── tui/
│   │   ├── app.go            # root model; owns screen-switching state machine
│   │   ├── menu.go           # Main Menu screen
│   │   ├── configure.go      # Configure Directories screen (huh form)
│   │   ├── settings.go       # Manage Settings File screen (bubbles list)
│   │   └── templates.go      # Manage Templates screen (bubbles list)
│   └── symlink/
│       └── symlink.go        # create, read, remove symlink helpers; JSON validation
└── templates/
    ├── web-node-react-ts.json
    ├── python-dev.json
    ├── web-node-react-ts-openrouter.json
    └── python-openrouter.json
```

---

## Persistent Config

Stored at `~/.config/cc-set-tui/config.json`:

```json
{
  "settings_dir": "~/claude-settings",
  "symlink_target": "~/.claude/settings.local.json"
}
```

- Loaded at startup; written on Save in Configure Directories screen
- `~` is expanded to `$HOME` at read/write time
- If the file does not exist, defaults are used and written on first Save

---

## Screens

### Main Menu
- Four numbered options: Configure Directories, Manage Settings File, Manage Templates, Exit
- Footer line: `Current: <settings_dir> → <symlink_target>`
- If symlink target resolves, show `Active: <filename>` (★ prefix)
- Navigation: number keys or arrow keys + Enter

### Configure Directories (huh form)
- Two text fields: Settings Directory, Symlink Target
- Pre-populated with current values
- Save: writes config.json; creates `settings_dir` if it does not exist; creates parent of symlink target if needed
- Back/Esc: discard, return to Main Menu

### Manage Settings File (bubbles list)
- Lists all `.json` files found in `settings_dir`
- Active file (current symlink target) marked with ★
- Per-item keybindings shown in footer: `[a]ctivate [e]dit [d]elete [n]ew`
- **Activate:** validates JSON → creates/replaces symlink → returns to this screen with updated ★
- **Edit:** `tea.ExecProcess($EDITOR path)` → resume on return
- **Delete:** confirmation prompt → delete file → refresh list
- **New from template:** sub-screen lists available templates → user picks one → prompted for filename → file copied to `settings_dir` → `$EDITOR` opened → return to list
- Back/Esc: Main Menu

### Manage Templates (bubbles list)
- Two sections: Built-in templates (read-only), User templates (`~/.config/cc-set-tui/templates/`)
- Keybindings: `[e]dit [n]ew [d]elete`
- **Edit:** if built-in, copy to user templates dir first, then open `$EDITOR`
- **New:** open `$EDITOR` with blank file in user templates dir; prompt for filename first
- **Delete:** user templates only; confirmation prompt
- Back/Esc: Main Menu

---

## Editor Integration

```go
// Suspend Bubble Tea, run editor, resume
editor := os.Getenv("EDITOR")
if editor == "" {
    editor = "nano"
}
return m, tea.ExecProcess(exec.Command(editor, path), func(err error) tea.Msg {
    return editorFinishedMsg{err}
})
```

---

## Symlink Helpers (`internal/symlink`)

| Function | Behaviour |
|----------|-----------|
| `Activate(src, target string)` | Validates `src` is valid JSON → removes existing symlink/file at `target` → `os.Symlink(src, target)` |
| `ReadActive(target string)` | `os.Readlink(target)` → returns base filename or `""` |
| `Remove(path string)` | `os.Remove(path)` with existence check |

---

## Bundled Templates

| File | Description |
|------|-------------|
| `web-node-react-ts.json` | Node/React/TS permissions + `NODE_ENV=development` |
| `python-dev.json` | Python toolchain permissions + unbuffered/no-bytecode env |
| `web-node-react-ts-openrouter.json` | Above + OpenRouter env vars |
| `python-openrouter.json` | Above + OpenRouter env vars |

Templates embedded at compile time via `//go:embed templates/*` in `internal/tui/app.go` or a dedicated `embed.go`.

---

## Error Handling

- Missing `settings_dir`: offer to create it (prompt on Manage Settings entry)
- Missing symlink target parent: auto-create on Activate
- Invalid JSON on Activate: show error message in list footer, do not update symlink
- `$EDITOR` not set: fall back to `nano`
- File permission errors: surface inline as status messages, stay on current screen

---

## Build & Distribution

### Makefile targets
```makefile
build:   go build -o cc-set-tui .
install: cp cc-set-tui ~/bin/
clean:   rm -f cc-set-tui
```

### install.sh
```bash
#!/bin/bash
go build -o cc-set-tui . && mkdir -p ~/bin && cp cc-set-tui ~/bin/
echo "Done. Make sure ~/bin is in your PATH."
```

---

## Git / GitHub

1. `git init`
2. Initial commit: all source files
3. `gh repo create cc-set-tui --public --source=. --remote=origin --push`

---

## Quality Bar

- TUI never exits to shell except on explicit Exit selection
- All screens loop back to themselves or Main Menu after every action
- JSON validated before symlink creation
- Symlink status shown on Main Menu and Manage Settings screen
- Single binary, no runtime dependencies
