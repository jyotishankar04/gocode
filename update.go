package main

import (
	"os"
	"path/filepath"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	// 1. Terminal Window resize event
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		// CHANGED: Added component resizing logic here inside Update() instead of View().
		// Modifying sizes inside View() failed because View() receives a value receiver copy of model.
		treeWidth := 30
		mainHeight := m.height - 3
		m.fileTree.SetSize(treeWidth-2, mainHeight-2)

		// CHANGED: Resize all open tab textareas on window resize so scrolling works cleanly
		editorWidth := m.width - treeWidth - 2
		for i := range m.tabs {
			m.tabs[i].Content.SetWidth(editorWidth - 4)
			m.tabs[i].Content.SetHeight(mainHeight - 4)
		}
		return m, nil

	// 2. Global Keyboard input events

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit

		case "tab":
			if m.focus == FocusTree {
				if len(m.tabs) > 0 {
					m.focus = FocusEditor
					// CHANGED: Explicitly focus the active textarea when switching focus to editor
					m.tabs[m.activeTabIndex].Content.Focus()
					m.statusMessage = "Focus: Active Buffer | Save: Ctrl+S"
				} else {
					m.statusMessage = "Cannot focus editor: No file open"
				}
			} else {
				m.focus = FocusTree
				m.statusMessage = "Focus: File Explorer | Select: Enter"
			}
			return m, nil
		case "ctrl+tab":
			if len(m.tabs) > 0 {
				m.activeTabIndex = (m.activeTabIndex + 1) % len(m.tabs)
				// CHANGED: Ensure newly focused tab gains input focus
				m.tabs[m.activeTabIndex].Content.Focus()
			}
			return m, nil

		case "ctrl+shift+tab":
			if len(m.tabs) > 0 {
				m.activeTabIndex = ((m.activeTabIndex - 1) + len(m.tabs)) % len(m.tabs)
				// CHANGED: Ensure newly focused tab gains input focus
				m.tabs[m.activeTabIndex].Content.Focus()
			}
			return m, nil

		// Close the currnet tab
		case "ctrl+w":
			if len(m.tabs) > 0 {
				// Remove the current tab
				m.tabs = append(m.tabs[:m.activeTabIndex], m.tabs[m.activeTabIndex+1:]...)
				// Adjust avtive index safely
				if m.activeTabIndex >= len(m.tabs) && m.activeTabIndex > 0 {
					m.activeTabIndex--
				}
				// If no tabs left focus back to the file explorer
				if len(m.tabs) == 0 {
					m.focus = FocusTree
					m.statusMessage = "All files closed | Focus: File Explorer"
				} else {
					// CHANGED: Keep focus on the new active tab
					m.tabs[m.activeTabIndex].Content.Focus()
				}
			}
			return m, nil
		// Save Active Buffer
		case "ctrl+s":
			if len(m.tabs) > 0 && m.focus == FocusEditor {
				activeTab := &m.tabs[m.activeTabIndex]
				err := os.WriteFile(activeTab.Path, []byte(activeTab.Content.Value()), 0644)
				if err != nil {
					m.statusMessage = "Error saving file: " + err.Error()
				} else {
					activeTab.IsDirty = false
					m.statusMessage = "File Saved Successfully: " + activeTab.Filename
				}
			}
			return m, nil

		}
		if m.focus == FocusTree {
			switch msg.String() {
			case "enter":

				selected, ok := m.fileTree.SelectedItem().(fileItem)
				if ok {

					// A: Open folder contents
					if selected.isDir {
						rootParentDir := filepath.Dir(m.rootDir)
						if rootParentDir == selected.path {
							return m, nil
						}
						items, err := loadDirectory(selected.path)
						if err != nil {
							m.statusMessage = "Cannot access directory: " + err.Error()
							return m, nil
						}

						m.currentDir = selected.path
						m.fileTree.SetItems(items)
						m.fileTree.ResetSelected()
						m.fileTree.Title = "EXPLORER " + filepath.Base(selected.path)
						m.statusMessage = "Opened folder: " + selected.fileName
						return m, nil
					} else {
						// B: Open file into the tab
						m.openFileInTab(selected.path, selected.fileName)
						m.focus = FocusEditor
						m.statusMessage = "Opened " + selected.fileName + " | Save: Ctrl+S"
						return m, nil
					}
				}
			case "backspace":
				rootParentDir := filepath.Dir(m.rootDir)
				parentDir := filepath.Dir(m.currentDir)
				if parentDir != m.currentDir && rootParentDir != parentDir {
					items, err := loadDirectory(parentDir)
					if err == nil {
						m.currentDir = parentDir
						m.fileTree.SetItems(items)
						m.fileTree.ResetSelected()
						m.fileTree.Title = "EXPLORER: " + filepath.Base(parentDir)
						m.statusMessage = "Navigated up to " + filepath.Base(parentDir)
					}
					return m, nil
				}

			}

		}
	}
	if m.focus == FocusTree {
		m.fileTree, cmd = m.fileTree.Update(msg)
		cmds = append(cmds, cmd)
	} else if m.focus == FocusEditor && len(m.tabs) > 0 {
		activeTab := &m.tabs[m.activeTabIndex]
		activeTab.Content.Focus()
		oldContent := activeTab.Content.Value()
		activeTab.Content, cmd = activeTab.Content.Update(msg)
		cmds = append(cmds, cmd)

		if activeTab.Content.Value() != oldContent {
			activeTab.IsDirty = true
		}
	}
	return m, tea.Batch(cmds...)
}

// Helper that handles the file opeing logic

func (m *model) openFileInTab(path, fileItem string) {
	// if file is already open in the tab jump to it
	for i, tab := range m.tabs {
		if tab.Path == path {
			m.activeTabIndex = i
			return
		}
	}
	// Read file content from disk
	content, err := os.ReadFile(path)
	if err != nil {
		m.statusMessage = "Failed to open file: " + err.Error()
		return
	}
	// Create a dedicated text area for this tab

	//  Compute exact bounds for the new textarea immediately upon creation
	treeWidth := 30
	editorWidth := m.width - treeWidth - 2
	mainHeight := m.height - 3
	ta := textarea.New()
	ta.SetValue(string(content))
	// Set explicit width & height to prevent text tearing during scrolling
	ta.SetWidth(editorWidth - 4)
	ta.SetHeight(mainHeight - 4)
	ta.Focus()
	ta.ShowLineNumbers = true
	// Create and append tab
	newTab := Tab{
		Path:     path,
		Filename: fileItem,
		Content:  ta,
		IsDirty:  false,
	}
	m.tabs = append(m.tabs, newTab)
	m.activeTabIndex = len(m.tabs) - 1
}
