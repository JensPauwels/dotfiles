package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// listKnownProjects returns the projects to suggest after a #: those in the
// todos, most used first, then the folders in ~/dev and one level below.
func listKnownProjects(todos []todo) []string {
	uses := map[string]int{}
	for _, t := range todos {
		if project := getProject(t.text); project != "" {
			uses[project]++
		}
	}

	var projects []string
	for project := range uses {
		projects = append(projects, project)
	}

	sort.Slice(projects, func(i, j int) bool {
		if uses[projects[i]] != uses[projects[j]] {
			return uses[projects[i]] > uses[projects[j]]
		}

		return projects[i] < projects[j]
	})

	dev := filepath.Join(os.Getenv("HOME"), "dev")
	topFolders, _ := filepath.Glob(filepath.Join(dev, "*"))
	subFolders, _ := filepath.Glob(filepath.Join(dev, "*", "*"))
	for _, folder := range append(topFolders, subFolders...) {
		name, _ := filepath.Rel(dev, folder)
		isHidden := strings.HasPrefix(filepath.Base(name), ".")
		if isHidden || uses[name] > 0 || !isDir(folder) {
			continue
		}

		projects = append(projects, name)
	}

	return projects
}

// getProjectSuggestions returns at most five projects for what was typed
// after the #: those starting with it first, then those containing it.
func getProjectSuggestions(projects []string, typed string) []string {
	typed = strings.ToLower(typed)
	var starting, containing []string
	for _, project := range projects {
		name := strings.ToLower(project)
		switch {
		case name == typed:
			continue
		case strings.HasPrefix(name, typed) || strings.Contains(name, "/"+typed):
			starting = append(starting, project)
		case strings.Contains(name, typed):
			containing = append(containing, project)
		}
	}

	suggestions := append(starting, containing...)
	return suggestions[:min(len(suggestions), 5)]
}
