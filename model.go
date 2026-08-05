package main

import (
	"charm.land/bubbles/v2/list"

	"charm.land/bubbles/v2/textarea"
)

// 1. Focus States

type PaneFocus int

const (
	FocusTree PaneFocus = iota

	FocusEditor
)

// 2. Tab Representations

type Tab struct {
	Path string

	Filename string

	Content textarea.Model // each tab has its own textarea isolated from other tabs

	IsDirty bool // unsaved changes

}

type model struct {

	// Focus Navigation

	focus PaneFocus

	// Window Dimensions

	width int

	height int

	// Left sidebar

	fileTree list.Model

	currentDir string
	rootDir    string

	// Right sidebar: tabs and editor

	tabs []Tab

	activeTabIndex int

	// Bottom status bar

	statusMessage string
}

// Custom list items for file tree

type fileItem struct {
	title string

	path string

	isDir bool

	fileName string
}

func (i fileItem) Title() string { return i.title }

func (i fileItem) Description() string { return "" }

func (i fileItem) FilterValue() string { return i.title }
