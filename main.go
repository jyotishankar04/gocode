package main

import (
	"fmt"

	"log"

	"os"

	tea "charm.land/bubbletea/v2"
)

func (m model) Init() tea.Cmd {

	return nil

}

func initialModel() model {

	pwd, err := os.Getwd()

	if err != nil {

		log.Fatalf("Error retrieving working directoryL %v ", err)

	}

	tree, err := newFileExplorer(pwd)

	if err != nil {

		log.Fatalf("Error reading directory %v", err)

	}

	return model{
		rootDir: pwd,

		focus: FocusTree,

		width: 0,

		height: 0,

		fileTree: tree,

		currentDir: pwd,

		tabs: []Tab{},

		activeTabIndex: 0,

		statusMessage: "Tab: Focus Pane | Enter: Openfile | Ctrl+C Quit",
	}

}

func main() {

	p := tea.NewProgram(initialModel())

	if _, err := p.Run(); err != nil {

		fmt.Printf("Error starting termcode: %v\n", err)

		os.Exit(1)

	}

}
