package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// The todos live in one markdown file: a heading per list, "- [ ]" lines, and
// a Done list whose lines start with the day they were done.

type todo struct {
	text   string // as typed, with its #project tags
	list   string // today | next | someday
	done   bool
	doneOn string // YYYY-MM-DD
}

var todoLists = []string{"today", "next", "someday"}

var listTitles = map[string]string{"today": "Today", "next": "Next", "someday": "Someday"}

var projectTag = regexp.MustCompile(`(^|\s)#([A-Za-z](?:[\w/.-]*\w)?)`)

var donePrefix = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}) (.*)$`)

func getTodoPath() string {
	return envOr("HOME_TODO", filepath.Join(os.Getenv("HOME"), ".config/home/todo.md"))
}

func getToday() string { return time.Now().Format("2006-01-02") }

func getProject(text string) string {
	match := projectTag.FindStringSubmatch(text)
	if match == nil {
		return ""
	}

	return match[2]
}

func removeProjectTags(text string) string {
	return strings.Join(strings.Fields(projectTag.ReplaceAllString(text, " ")), " ")
}

func loadTodos(path string) ([]todo, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	list := "today"
	var todos []todo
	for _, line := range strings.Split(string(data), "\n") {
		if heading, isHeading := strings.CutPrefix(line, "# "); isHeading {
			list = getListFromHeading(heading)
			continue
		}

		if text, isOpen := strings.CutPrefix(line, "- [ ] "); isOpen {
			todos = append(todos, todo{text: text, list: list})
			continue
		}

		text, isDone := strings.CutPrefix(line, "- [x] ")
		if !isDone {
			continue
		}

		doneTodo := todo{text: text, list: "today", done: true}
		if match := donePrefix.FindStringSubmatch(text); match != nil {
			doneTodo.doneOn, doneTodo.text = match[1], match[2]
		}

		todos = append(todos, doneTodo)
	}

	return todos, nil
}

// A heading that is not one of the lists (say "# Inbox") counts as Next.
func getListFromHeading(heading string) string {
	list := strings.ToLower(strings.TrimSpace(heading))
	if list == "done" || listTitles[list] != "" {
		return list
	}

	return "next"
}

func saveTodos(path string, todos []todo) error {
	var b strings.Builder
	for _, list := range todoLists {
		fmt.Fprintf(&b, "# %s\n\n", listTitles[list])
		for _, t := range todos {
			if !t.done && t.list == list {
				fmt.Fprintf(&b, "- [ ] %s\n", t.text)
			}
		}

		b.WriteString("\n")
	}

	b.WriteString("# Done\n\n")
	for _, t := range todos {
		if t.done {
			fmt.Fprintf(&b, "- [x] %s %s\n", t.doneOn, t.text)
		}
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0o644); err != nil {
		return err
	}

	return os.Rename(tmp, path)
}

// findProjectDir returns where an agent for the project should start: the
// folder of the project, else of its parent (pawshake/feature-x › pawshake),
// else home.
func findProjectDir(project string) string {
	for name := project; name != ""; name = getParentProject(name) {
		if dir := findFolderOfProject(name); dir != "" {
			return dir
		}
	}

	return os.Getenv("HOME")
}

func getParentProject(project string) string {
	i := strings.LastIndex(project, "/")
	if i < 0 {
		return ""
	}

	return project[:i]
}

// findFolderOfProject looks for the linked repository with that name, else
// ~/dev/PROJECT, ~/dev/*/PROJECT or ~/PROJECT; "" when there is none.
func findFolderOfProject(project string) string {
	home := os.Getenv("HOME")
	wanted := strings.ToLower(project)
	for key, entry := range loadRegistry() {
		_, name, _ := strings.Cut(key, "/")
		if key == wanted || name == wanted || strings.ToLower(filepath.Base(entry.Path)) == wanted {
			return entry.Path
		}
	}

	candidates, _ := filepath.Glob(filepath.Join(home, "dev", "*", project))
	candidates = append([]string{filepath.Join(home, "dev", project)}, candidates...)
	candidates = append(candidates, filepath.Join(home, project))
	for _, dir := range candidates {
		if isDir(dir) {
			return dir
		}
	}

	return ""
}
