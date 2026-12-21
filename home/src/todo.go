package main

import (
	"fmt"
	"os/exec"
	"slices"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// home todo: Today, Next and Someday lists in a popup, driven with vim keys.
// Enter starts Claude on a todo, in the repository of its #project.

type todoApp struct {
	path      string
	todos     []todo
	undo      [][]todo
	selected  int // index into todos, -1 when there are none
	top       int
	byProject bool

	editor          *lineEditor
	isNewTodo       bool
	knownProjects   []string
	suggestionIndex int
	filter          *lineEditor
	query           string
	pending         string // g or d, waiting for its second key

	width, height int
	status        string
	after         func() error
}

type todoLine struct {
	heading string
	index   int // into todos; -1 for a heading or a blank line
}

type editorClosedMsg struct{ err error }

func cmdTodo(args []string) error {
	if len(args) > 0 && args[0] == "status" {
		printStatusPill()
		return nil
	}

	todos, err := loadTodos(getTodoPath())
	if err != nil {
		return err
	}

	app := &todoApp{path: getTodoPath(), todos: todos}
	app.selected = app.getFirstVisible()
	if _, err := tea.NewProgram(app, tea.WithAltScreen()).Run(); err != nil {
		return err
	}

	if app.after != nil {
		return app.after()
	}

	return nil
}

// printStatusPill is for the tmux status line: a pill with the first todo
// for today and how many more there are; nothing when today is empty.
func printStatusPill() {
	todos, _ := loadTodos(getTodoPath())
	var today []todo
	for _, t := range todos {
		if !t.done && t.list == "today" {
			today = append(today, t)
		}
	}

	if len(today) == 0 {
		return
	}

	more := ""
	if len(today) > 1 {
		more = fmt.Sprintf(" #[fg=%s]+%d", string(cDim), len(today)-1)
	}

	text := trunc(removeProjectTags(today[0].text), 32)
	fmt.Printf("#[fg=%[1]s]\ue0b6#[bg=%[1]s,fg=%[2]s,bold]\uf0ae #[fg=%[3]s,nobold]%[4]s%[5]s#[bg=default,fg=%[1]s]\ue0b4  ", cPill, string(cAccent), string(cFg), text, more)
}

func (a *todoApp) Init() tea.Cmd { return nil }

func (a *todoApp) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
	case statusMsg:
		a.status = msg.text
	case doneMsg:
		a.after = msg.after
		return a, tea.Quit
	case editorClosedMsg:
		a.reloadTodos(msg.err)
	case tea.KeyMsg:
		return a, a.handleKeys(msg)
	}

	return a, nil
}

// Keys typed fast (or sent by tmux) can arrive as one message; outside text
// input each of them is a command of its own.
func (a *todoApp) handleKeys(msg tea.KeyMsg) tea.Cmd {
	isTyping := a.filter != nil || (a.editor != nil && a.editor.isInsert)
	if msg.Type != tea.KeyRunes || len(msg.Runes) < 2 || isTyping {
		return a.handleKey(msg)
	}

	var cmds []tea.Cmd
	for i, r := range msg.Runes {
		cmds = append(cmds, a.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}))
		isTyping = a.filter != nil || (a.editor != nil && a.editor.isInsert)
		if isTyping {
			rest := msg.Runes[i+1:]
			if len(rest) > 0 {
				cmds = append(cmds, a.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: rest}))
			}

			break
		}
	}

	return tea.Batch(cmds...)
}

func (a *todoApp) handleKey(msg tea.KeyMsg) tea.Cmd {
	if a.editor != nil {
		a.handleEditorKey(msg)
		return nil
	}

	if a.filter != nil {
		a.handleFilterKey(msg)
		return nil
	}

	key := msg.String()
	a.status = ""
	if a.pending != "" {
		combo := a.pending + key
		a.pending = ""
		a.handleCombo(combo)
		return nil
	}

	visible := a.getVisible()
	position := slices.Index(visible, a.selected)
	switch key {
	case "ctrl+c", "q":
		return tea.Quit
	case "esc":
		if a.query == "" {
			return tea.Quit
		}

		a.query = ""
	case "j", "down":
		a.selectAt(visible, position+1)
	case "k", "up":
		a.selectAt(visible, position-1)
	case "ctrl+d":
		a.selectAt(visible, position+a.getBodyHeight()/2)
	case "ctrl+u":
		a.selectAt(visible, position-a.getBodyHeight()/2)
	case "G":
		a.selectAt(visible, len(visible)-1)
	case "g", "d":
		a.pending = key
	case "o":
		a.startNewTodo(1)
	case "O":
		a.startNewTodo(0)
	case "i", "I":
		a.startEditing(true, false)
	case "a", "A":
		a.startEditing(true, true)
	case "S":
		if a.hasSelection() {
			a.startEditing(true, false)
			a.editor.text, a.editor.cursor = nil, 0
		}
	case "x", " ":
		a.toggleDone()
	case "J":
		a.moveWithinList(1)
	case "K":
		a.moveWithinList(-1)
	case ">":
		a.moveToList(1)
	case "<":
		a.moveToList(-1)
	case "u":
		a.undoLastChange()
	case "tab":
		a.byProject = !a.byProject
	case "/":
		a.filter = newLineEditor(a.query, true, true)
	case "enter":
		return a.startClaude()
	case "E":
		return a.openInEditor()
	}

	return nil
}

func (a *todoApp) handleCombo(combo string) {
	switch combo {
	case "gg":
		a.selectAt(a.getVisible(), 0)
	case "dd":
		a.deleteSelected()
	}
}

func (a *todoApp) handleEditorKey(msg tea.KeyMsg) {
	if suggestions := a.getSuggestions(); len(suggestions) > 0 {
		isSuggestionKey := a.handleSuggestionKey(msg.String(), suggestions)
		if isSuggestionKey {
			return
		}
	}

	a.suggestionIndex = 0
	result := a.editor.handleKey(msg)
	if result == editing {
		return
	}

	text := strings.TrimSpace(a.editor.String())
	isNewTodo := a.isNewTodo
	a.editor, a.isNewTodo = nil, false
	if isNewTodo && (result == editCancelled || text == "") {
		a.removeTodo(a.selected)
		a.undo = a.undo[:len(a.undo)-1]
		return
	}

	if result == editCancelled {
		return
	}

	if text == "" {
		a.saveUndo()
		a.removeTodo(a.selected)
		a.saveTodos()
		return
	}

	if !isNewTodo {
		a.saveUndo()
	}

	a.todos[a.selected].text = text
	a.saveTodos()
}

// handleSuggestionKey completes a #project with tab, and picks another of
// the suggestions with ^n and ^p.
func (a *todoApp) handleSuggestionKey(key string, suggestions []string) bool {
	switch key {
	case "tab":
		a.editor.replaceWordBeforeCursor(fmt.Sprintf("#%s", suggestions[a.suggestionIndex%len(suggestions)]))
		a.suggestionIndex = 0
	case "ctrl+n", "down":
		a.suggestionIndex = (a.suggestionIndex + 1) % len(suggestions)
	case "ctrl+p", "up":
		a.suggestionIndex = (a.suggestionIndex - 1 + len(suggestions)) % len(suggestions)
	default:
		return false
	}

	return true
}

// getSuggestions returns the projects for the #word being typed, if any.
func (a *todoApp) getSuggestions() []string {
	if a.editor == nil || !a.editor.isInsert {
		return nil
	}

	typed, isProject := strings.CutPrefix(a.editor.getWordBeforeCursor(), "#")
	if !isProject {
		return nil
	}

	return getProjectSuggestions(a.knownProjects, typed)
}

func (a *todoApp) handleFilterKey(msg tea.KeyMsg) {
	result := a.filter.handleKey(msg)
	if result == editCancelled || msg.String() == "esc" {
		a.query, a.filter = "", nil
		return
	}

	a.query = a.filter.String()
	if result == editSaved {
		a.filter = nil
	}

	if visible := a.getVisible(); !slices.Contains(visible, a.selected) {
		a.selectAt(visible, 0)
	}
}

func (a *todoApp) hasSelection() bool { return a.selected >= 0 && a.selected < len(a.todos) }

func (a *todoApp) selectAt(visible []int, position int) {
	if len(visible) == 0 {
		a.selected = -1
		return
	}

	a.selected = visible[max(min(position, len(visible)-1), 0)]
}

func (a *todoApp) getFirstVisible() int {
	visible := a.getVisible()
	if len(visible) == 0 {
		return -1
	}

	return visible[0]
}

// startNewTodo opens an empty todo next to the selected one (offset 1: after
// it, 0: before it), in its list and with its #project in the projects view.
func (a *todoApp) startNewTodo(offset int) {
	a.saveUndo()
	newTodo := todo{list: "today"}
	at := len(a.todos)
	if a.hasSelection() {
		current := a.todos[a.selected]
		at = a.selected + offset
		if !current.done {
			newTodo.list = current.list
		}

		if project := getProject(current.text); a.byProject && project != "" {
			newTodo.text = fmt.Sprintf(" #%s", project)
		}
	}

	a.todos = slices.Insert(a.todos, at, newTodo)
	a.selected = at
	a.isNewTodo = true
	a.knownProjects = listKnownProjects(a.todos)
	a.editor = newLineEditor(newTodo.text, true, false)
}

func (a *todoApp) startEditing(isInsert bool, atEnd bool) {
	if !a.hasSelection() {
		return
	}

	a.knownProjects = listKnownProjects(a.todos)
	a.editor = newLineEditor(a.todos[a.selected].text, isInsert, atEnd)
}

func (a *todoApp) toggleDone() {
	if !a.hasSelection() {
		return
	}

	a.saveUndo()
	current := &a.todos[a.selected]
	current.done = !current.done
	current.doneOn = ""
	if current.done {
		current.doneOn = getToday()
	}

	a.saveTodos()
}

func (a *todoApp) deleteSelected() {
	if !a.hasSelection() {
		return
	}

	a.saveUndo()
	a.removeTodo(a.selected)
	a.saveTodos()
	a.status = "deleted · u brings it back"
}

func (a *todoApp) removeTodo(index int) {
	visible := a.getVisible()
	position := slices.Index(visible, index)
	a.todos = slices.Delete(a.todos, index, index+1)
	visible = a.getVisible()
	a.selectAt(visible, position)
}

// moveWithinList swaps the selected todo with its neighbour in the same list.
func (a *todoApp) moveWithinList(direction int) {
	if !a.hasSelection() || a.byProject {
		return
	}

	current := a.todos[a.selected]
	for i := a.selected + direction; i >= 0 && i < len(a.todos); i += direction {
		if a.todos[i].done != current.done || a.todos[i].list != current.list {
			continue
		}

		a.saveUndo()
		a.todos[i], a.todos[a.selected] = a.todos[a.selected], a.todos[i]
		a.selected = i
		a.saveTodos()
		return
	}
}

// moveToList moves the selected todo one list later (Today › Next › Someday)
// or earlier, to the end of that list.
func (a *todoApp) moveToList(direction int) {
	if !a.hasSelection() || a.todos[a.selected].done {
		return
	}

	current := a.todos[a.selected]
	listIndex := slices.Index(todoLists, current.list) + direction
	if listIndex < 0 || listIndex >= len(todoLists) {
		return
	}

	a.saveUndo()
	current.list = todoLists[listIndex]
	a.todos = slices.Delete(a.todos, a.selected, a.selected+1)
	a.todos = append(a.todos, current)
	a.selected = len(a.todos) - 1
	a.saveTodos()
	a.status = fmt.Sprintf("moved to %s", listTitles[current.list])
}

func (a *todoApp) saveUndo() {
	a.undo = append(a.undo, slices.Clone(a.todos))
}

func (a *todoApp) undoLastChange() {
	if len(a.undo) == 0 {
		a.status = "nothing to undo"
		return
	}

	a.todos = a.undo[len(a.undo)-1]
	a.undo = a.undo[:len(a.undo)-1]
	if !a.hasSelection() {
		a.selected = a.getFirstVisible()
	}

	a.saveTodos()
}

func (a *todoApp) saveTodos() {
	if err := saveTodos(a.path, a.todos); err != nil {
		a.status = err.Error()
		return
	}

	if inTmux() {
		tmux("refresh-client", "-S")
	}
}

func (a *todoApp) reloadTodos(err error) {
	if err != nil {
		a.status = err.Error()
		return
	}

	todos, err := loadTodos(a.path)
	if err != nil {
		a.status = err.Error()
		return
	}

	a.todos, a.undo = todos, nil
	a.selected = a.getFirstVisible()
}

// startClaude opens a new tmux window in the todo's project with Claude, and
// the todo as its first prompt.
func (a *todoApp) startClaude() tea.Cmd {
	if !a.hasSelection() {
		return nil
	}

	text := a.todos[a.selected].text
	return func() tea.Msg {
		if _, err := exec.LookPath("claude"); err != nil {
			return statusMsg{"claude is not installed", false}
		}

		project := getProject(text)
		name := project
		if name == "" {
			name = "todo"
		}

		return open(name, findProjectDir(project), "claude", removeProjectTags(text))
	}
}

func (a *todoApp) openInEditor() tea.Cmd {
	if err := saveTodos(a.path, a.todos); err != nil {
		a.status = err.Error()
		return nil
	}

	editor := exec.Command(envOr("EDITOR", "nvim"), a.path)
	return tea.ExecProcess(editor, func(err error) tea.Msg { return editorClosedMsg{err} })
}

// getVisible returns the indexes of the todos on screen, in screen order.
func (a *todoApp) getVisible() []int {
	var visible []int
	for _, line := range a.getLines() {
		if line.index >= 0 {
			visible = append(visible, line.index)
		}
	}

	return visible
}

func (a *todoApp) isMatchingQuery(t todo) bool {
	if a.query == "" {
		return true
	}

	return strings.Contains(strings.ToLower(t.text), strings.ToLower(a.query))
}

// getLines lays out the screen: the lists, or one group per project, and
// then what was done today.
func (a *todoApp) getLines() []todoLine {
	var open, doneToday []int
	for i, t := range a.todos {
		isShown := a.isMatchingQuery(t) || (a.editor != nil && i == a.selected)
		if !isShown {
			continue
		}

		if !t.done {
			open = append(open, i)
			continue
		}

		if t.doneOn == getToday() {
			doneToday = append(doneToday, i)
		}
	}

	var lines []todoLine
	addGroup := func(heading string, indexes []int) {
		if a.query != "" && len(indexes) == 0 {
			return
		}

		if len(lines) > 0 {
			lines = append(lines, todoLine{index: -1})
		}

		lines = append(lines, todoLine{heading: heading, index: -1})
		for _, i := range indexes {
			lines = append(lines, todoLine{index: i})
		}
	}

	if a.byProject {
		for _, group := range a.groupByProject(open) {
			addGroup(group.project, group.indexes)
		}
	}

	if !a.byProject {
		for _, list := range todoLists {
			addGroup(listTitles[list], slices.DeleteFunc(slices.Clone(open), func(i int) bool { return a.todos[i].list != list }))
		}
	}

	if len(doneToday) > 0 {
		addGroup("Done today", doneToday)
	}

	return lines
}

type projectGroup struct {
	project string
	indexes []int
}

func (a *todoApp) groupByProject(open []int) []projectGroup {
	byProject := map[string][]int{}
	for _, list := range todoLists {
		for _, i := range open {
			if a.todos[i].list == list {
				project := getProject(a.todos[i].text)
				byProject[project] = append(byProject[project], i)
			}
		}
	}

	var groups []projectGroup
	for project, indexes := range byProject {
		groups = append(groups, projectGroup{project, indexes})
	}

	sort.Slice(groups, func(i, j int) bool {
		if groups[i].project == "" || groups[j].project == "" {
			return groups[j].project == ""
		}

		return groups[i].project < groups[j].project
	})

	for i := range groups {
		if groups[i].project == "" {
			groups[i].project = "No project"
			continue
		}

		groups[i].project = fmt.Sprintf("#%s", groups[i].project)
	}

	return groups
}

func (a *todoApp) getBodyHeight() int { return max(a.height-4, 1) }
