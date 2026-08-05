package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	accentColor   = lipgloss.Color("#DE3163")
	inactiveColor = lipgloss.Color("#444444")
	statusBgColor = lipgloss.Color("#222222")

	// Border Styles for Focused vs Unfocused Panes
	activePaneStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accentColor)

	inactivePaneStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(inactiveColor)

	tabActiveStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#fff")).
			Background(accentColor).
			Padding(0, 1).
			Bold(true)

	tabInactiveStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#fff")).
				Background(statusBgColor).
				Padding(0, 1)
	// Bottom Status Bar Style
	statusBarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(statusBgColor).
			Padding(0, 1)
)

func (m model) View() tea.View {
	// 1. Guard Clause: Wait untill terminal size reported
	if m.width == 0 || m.height == 0 {
		return tea.NewView("Initializing gocode layout...")
	}
	// 2. Dynamic Bonds Calculation
	treeWidth := 30
	editorWidth := m.width - treeWidth - 2
	mainHeight := m.height - 3 // Leave space for tabs (1 line ) and for status bar (2 lines)

	// 3. Render top tabs bar
	var tabViews []string
	for i, tab := range m.tabs {
		title := tab.Filename
		if tab.IsDirty {
			title += " *"
		}

		if i == m.activeTabIndex {
			tabViews = append(tabViews, tabActiveStyle.Render(title))
		} else {
			tabViews = append(tabViews, tabInactiveStyle.Render(title))
		}
	}
	tabsBar := " No open files "
	if len(tabViews) > 0 {
		tabsBar = lipgloss.JoinHorizontal(lipgloss.Top, tabViews...)
	}

	// 4. Render left sidebar (Explorer)
	treeStyle := inactivePaneStyle
	if m.focus == FocusTree {
		treeStyle = activePaneStyle
	}

	// Resize inner list compoent to fit container
	treePane := treeStyle.Width(treeWidth - 2).
		Height(mainHeight - 2).
		Render(m.fileTree.View())

		// 5. Render the main area
	editorStyle := inactivePaneStyle
	if m.focus == FocusEditor {
		editorStyle = activePaneStyle
	}
	var editorContent string
	if len(m.tabs) > 0 {
		activeTab := m.tabs[m.activeTabIndex]
		// Match inner textarea size to active right pane
		editorContent = activeTab.Content.View()
	} else {
		editorContent = lipgloss.NewStyle().Foreground(inactiveColor).Render("\n No file open.\n\n  • Press [Tab] to focus Explorer\n  • Press [Enter] on a file to open")
	}

	editorPane := editorStyle.
		Width(editorWidth - 2).
		Height(mainHeight - 2).
		Render(editorContent)

	// 6. Horizontal Join (Tree + Editor side by side)
	centerArea := lipgloss.JoinHorizontal(lipgloss.Top, treePane, editorPane)

	// 7. Render bottom status bar
	modeText := "--EXPLORER MODE--"
	if m.focus == FocusEditor {
		modeText = "-- EDITOR MODE --"
	}
	statusText := fmt.Sprintf("%s | %s", modeText, m.statusMessage)
	statusBar := statusBarStyle.Width(m.width).Render(statusText)

	// 8. Final Vertical Assembly
	return tea.NewView(lipgloss.JoinVertical(
		lipgloss.Left,
		tabsBar,
		centerArea,
		statusBar,
	))
}
