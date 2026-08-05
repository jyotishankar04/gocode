# gocode

A terminal-based code editor built in Go, powered by [Bubble Tea](https://github.com/charmbracelet/bubbletea) and the [Charmbracelet](https://charm.sh/) ecosystem.

![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat-square&logo=go)

**gocode** is a learning project that explores terminal user interface (TUI) development in Go. It features a dual-pane layout with a file explorer on the left and a tabbed text editor on the right — all running inside your terminal.

![gocode demo](screenshots/gocode.gif)

> [Watch in higher quality on Cloudinary](https://res.cloudinary.com/djby1yfko/video/upload/v1785961567/ezgif-14cc21106aa5bb38_sgsc3x.mp4)

## Features

- **File Explorer** — Browse directories with folders listed first, a ".." entry for parent navigation, and built-in filtering (press `/` to search).
- **Tabbed Editor** — Open multiple files simultaneously. Switch tabs, close them, and save changes to disk.
- **Dual-Pane Focus** — Toggle between the explorer and editor panes with `Tab`.
- **Dirty-file Indicators** — Unsaved files show an asterisk (`*`) in the tab bar.
- **Keyboard-driven** — Every action has a shortcut. No mouse required.
- **Lipgloss Styling** — Rounded borders, accent colors, and active/inactive pane highlighting.

## Screenshots

### File Explorer (Left Sidebar)

![Left sidebar](screenshots/left-sidebar.png)

### Text Editor Area

![Text editor](screenshots/text-editor-area.png)

### Tab Bar

![Tabs bar](screenshots/top-tabs-bar.png)

### Status Bar

![Status bar](screenshots/bottom-status-bar.png)

## Installation

```bash
# Clone the repository
git clone https://github.com/jyotishankar04/gocode.git
cd gocode

# Build
go build -o gocode .

# Run
./gocode
```

Or run directly without building:

```bash
go run .
```

> [!NOTE]
> Requires **Go 1.26+**.

## Usage

Launch gocode from any directory — it opens that directory in the file explorer.

```
gocode
```

### Keyboard Shortcuts

| Key               | Action                                       |
| ----------------- | -------------------------------------------- |
| `↑` `↓`           | Navigate file tree or scroll editor          |
| `Enter`           | Open selected directory or file              |
| `Tab`             | Switch focus between Explorer and Editor     |
| `Ctrl+Tab`        | Next tab                                     |
| `Ctrl+Shift+Tab`  | Previous tab                                 |
| `Ctrl+W`          | Close active tab                             |
| `Ctrl+S`          | Save active file                             |
| `Backspace`       | Go up one directory level                    |
| `/`               | Filter files in explorer                     |
| `Ctrl+C`          | Quit                                         |

## Architecture

```
gocode/
├── main.go      # Entry point — initializes and runs the Bubble Tea program
├── model.go     # Data structures — model, Tab, fileItem, PaneFocus
├── storage.go   # File I/O — directory loading, file explorer setup
├── update.go    # Event handling — keyboard, resize, focus, file operations
└── view.go      # Layout — pane rendering, tab bar, status bar (Lipgloss)
```

The app follows the **Elm Architecture** pattern that Bubble Tea enforces: a `Model` holds all state, `Update` handles incoming messages, and `View` renders the UI.

## Built With

- **[Bubble Tea](https://github.com/charmbracelet/bubbletea)** — The fun, functional, and stateful TUI framework for Go.
- **[Bubbles](https://github.com/charmbracelet/bubbles)** — Ready-made TUI components (`list`, `textarea`).
- **[Lipgloss](https://github.com/charmbracelet/lipgloss)** — Style definitions for terminal applications.

All three are part of the [Charmbracelet](https://charm.sh/) ecosystem — a collection of Go libraries for building beautiful command-line tools.
