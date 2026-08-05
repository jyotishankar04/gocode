package main

import (
	"log"
	"os"
	"path/filepath"

	"charm.land/bubbles/v2/list"
)

// Reads directory entries and converts them into fileItem structs
func loadDirectory(dir string) ([]list.Item, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Fatal("Error reading directory: ", err)
	}
	var items []list.Item

	// 1. Add ".." navigation entry if not at system root
	parentDir := filepath.Dir(dir)
	if parentDir != dir {
		items = append(items, fileItem{
			title:    "📁 .. (Go Up)",
			path:     parentDir,
			isDir:    true,
			fileName: "..",
		})
	}

	var dirs []list.Item
	var files []list.Item

	// 2. Separate nested folders and files
	for _, entry := range entries {
		fullPath := filepath.Join(dir, entry.Name())
		if entry.IsDir() {
			dirs = append(dirs, fileItem{
				title:    "📁 " + entry.Name(),
				path:     fullPath,
				isDir:    true,
				fileName: entry.Name(),
			})
		} else {
			files = append(files, fileItem{
				title:    "📄 " + entry.Name(),
				path:     fullPath,
				isDir:    false,
				fileName: entry.Name(),
			})
		}
	}
	// 3. Keep folders on top, files bellow
	items = append(items, dirs...)
	items = append(items, files...)
	return items, nil
}

// Configures and initializes the sidebar list component
func newFileExplorer(dir string) (list.Model, error) {
	items, err := loadDirectory(dir)
	if err != nil {
		return list.Model{}, err
	}

	// Use a compact list deletate (hide item descriptions to save horizontal space)
	delegate := list.NewDefaultDelegate()
	delegate.ShowDescription = false

	l := list.New(items, delegate, 0, 0)
	l.Title = "EXPLORER"
	l.SetShowTitle(true)
	l.SetShowStatusBar(true) // Enables built-in filtering (pressing "/")
	return l, nil

}
