# cc-set-tui

A Linux TUI for managing Claude Code's `settings.local.json` via symlinks.
Built with Go + [Bubble Tea](https://github.com/charmbracelet/bubbletea).

## What it does

Claude Code reads permissions and environment variables from
`~/.claude/settings.local.json`. `cc-set-tui` lets you maintain multiple
settings profiles as JSON files in a directory you control, then switch between
them instantly by updating a symlink.

## Install

Requires Go 1.21+.

```bash
git clone https://github.com/sries74/cc-set-tui
cd cc-set-tui
./install.sh
```

Or with make:

```bash
make install
```

Make sure `~/bin` is in your `PATH`:

```bash
echo 'export PATH="$HOME/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

## Usage

Run `cc-set-tui` to open the TUI.

### Main Menu

| Option | Action |
|--------|--------|
| 1. Configure Directories | Set where your settings files live and where the symlink points |
| 2. Manage Settings File | Activate, edit, create, or delete settings files |
| 3. Manage Templates | Browse and customize bundled templates |
| 4. Exit | Quit |

### Keyboard shortcuts (all screens)

| Key | Action |
|-----|--------|
| `↑` / `k` | Move up |
| `↓` / `j` | Move down |
| `Enter` | Confirm / select |
| `Esc` | Back / cancel |

### Settings screen extras

| Key | Action |
|-----|--------|
| `a` | Activate (create symlink to this file) |
| `e` | Edit in `$EDITOR` |
| `d` | Delete |
| `n` | New from template |

## Symlinks explained

When you activate a settings file, cc-set-tui creates a symlink:

```
~/.claude/settings.local.json -> /your/settings-dir/my-profile.json
```

Claude Code reads the symlink target transparently. Switching profiles is
instant and fully reversible.

## Bundled templates

| Template | Description |
|----------|-------------|
| `web-node-react-ts.json` | Node / React / TypeScript — npm, npx, git, read/write/edit |
| `python-dev.json` | Python toolchain — python, pip, uv, pytest, ruff, black, mypy |
| `web-node-react-ts-openrouter.json` | Above + OpenRouter env vars |
| `python-openrouter.json` | Above + OpenRouter env vars |

OpenRouter templates include placeholder API keys — edit them before activating.

## Config file

Stored at `~/.config/cc-set-tui/config.json`:

```json
{
  "settings_dir": "~/claude-settings",
  "symlink_target": "~/.claude/settings.local.json"
}
```

## User templates

Custom templates live at `~/.config/cc-set-tui/templates/`. Any `.json` file
there appears in the Templates screen alongside the built-ins.
