package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	sHeading = lipgloss.NewStyle().Bold(true).Foreground(cDim)
	sDone    = lipgloss.NewStyle().Foreground(cGray).Strikethrough(true)
	sBadge   = lipgloss.NewStyle().Foreground(cAccent)
)

func (a *todoApp) View() string {
	if a.width == 0 {
		return ""
	}

	rule := sGray.Render(strings.Repeat("─", a.width))
	parts := []string{a.renderHeader(), rule}
	parts = append(parts, a.renderBody()...)
	parts = append(parts, a.renderModeLine(), a.renderHints())
	for i, part := range parts {
		parts[i] = trunc(part, a.width)
	}

	return strings.Join(parts, "\n")
}

func (a *todoApp) renderHeader() string {
	todayCount, openCount := 0, 0
	for _, t := range a.todos {
		if t.done {
			continue
		}

		openCount++
		if t.list == "today" {
			todayCount++
		}
	}

	left := sTitle.Render(" todo") + sGray.Render(fmt.Sprintf("   %d today · %d open", todayCount, openCount))
	lists, projects := sAccent.Render("lists"), sGray.Render("projects")
	if a.byProject {
		lists, projects = sGray.Render("lists"), sAccent.Render("projects")
	}

	right := fmt.Sprintf("%s %s %s ", lists, sGray.Render("·"), projects)
	gap := max(a.width-lipgloss.Width(left)-lipgloss.Width(right), 1)
	return left + strings.Repeat(" ", gap) + right
}

func (a *todoApp) renderBody() []string {
	lines := a.getLines()
	height := a.getBodyHeight()
	selectedLine := slices.IndexFunc(lines, func(line todoLine) bool { return line.index == a.selected && line.index >= 0 })
	if selectedLine >= 0 && selectedLine < a.top {
		a.top = max(selectedLine-1, 0)
	}

	if selectedLine >= a.top+height {
		a.top = selectedLine - height + 1
	}

	a.top = max(min(a.top, len(lines)-height), 0)
	var body []string
	for _, line := range lines[a.top:min(a.top+height, len(lines))] {
		body = append(body, a.renderLine(line))
	}

	if len(a.todos) == 0 {
		body = append(body, sGray.Render("   nothing to do · o adds a todo"))
	}

	for len(body) < height {
		body = append(body, "")
	}

	return body
}

func (a *todoApp) renderLine(line todoLine) string {
	if line.index < 0 {
		return fmt.Sprintf(" %s", sHeading.Render(line.heading))
	}

	t := a.todos[line.index]
	isSelected := line.index == a.selected
	marker := "   "
	if isSelected {
		marker = sAccent.Render(" ▎ ")
	}

	if isSelected && a.editor != nil {
		return fmt.Sprintf("%s%s  %s", marker, sAccent.Render("○"), a.editor.render())
	}

	text := removeProjectTags(t.text)
	left := fmt.Sprintf("%s%s  %s", marker, sDim.Render("○"), sText.Render(text))
	if t.done {
		left = fmt.Sprintf("%s%s  %s", marker, sOK.Render("✓"), sDone.Render(text))
	}

	right := a.renderTodoTag(t)
	gap := max(a.width-lipgloss.Width(left)-lipgloss.Width(right)-1, 2)
	return left + strings.Repeat(" ", gap) + right
}

// renderTodoTag shows the project in the lists view, and the list in the
// projects view (only Today and Someday; Next is the usual case).
func (a *todoApp) renderTodoTag(t todo) string {
	if !a.byProject {
		if project := getProject(t.text); project != "" {
			return sGray.Render(project)
		}

		return ""
	}

	if t.done {
		return ""
	}

	switch t.list {
	case "today":
		return sBadge.Render("today")
	case "someday":
		return sGray.Render("someday")
	}

	return ""
}

func (a *todoApp) renderModeLine() string {
	switch {
	case a.editor != nil && a.editor.isInsert:
		return fmt.Sprintf(" %s%s", sWarn.Render("-- INSERT --"), a.renderSuggestions())
	case a.editor != nil:
		return fmt.Sprintf(" %s", sOK.Render("-- NORMAL --"))
	case a.filter != nil:
		return fmt.Sprintf(" %s%s", sAccent.Render("/"), a.filter.render())
	case a.query != "":
		return fmt.Sprintf(" %s%s", sAccent.Render("/"), sText.Render(a.query))
	case a.status != "":
		return fmt.Sprintf(" %s", sWarn.Render(a.status))
	}

	return ""
}

func (a *todoApp) renderHints() string {
	hint := func(key, what string) string { return sAccent.Render(key) + sGray.Render(" "+what) }
	var hints []string
	switch {
	case a.editor != nil && a.editor.isInsert:
		hints = []string{hint("esc", "normal"), hint("enter", "save"), hint("#name", "project"), hint("^c", "cancel")}
		if len(a.getSuggestions()) > 0 {
			hints = []string{hint("tab", "complete"), hint("^n ^p", "pick"), hint("enter", "save"), hint("esc", "normal")}
		}
	case a.editor != nil:
		hints = []string{hint("i a A", "insert"), hint("w b e", "move"), hint("x dw cw D C", "change"), hint("enter esc", "save"), hint("^c", "cancel")}
	case a.filter != nil:
		hints = []string{hint("enter", "keep filter"), hint("esc", "clear")}
	default:
		hints = []string{
			hint("o", "add"), hint("i", "edit"), hint("x", "done"), hint("dd", "del"),
			hint("><", "move"), hint("JK", "order"), hint("⏎", "claude"), hint("tab", "view"),
			hint("/", "find"), hint("u", "undo"), hint("E", "nvim"), hint("q", "quit"),
		}
	}

	return fmt.Sprintf(" %s", strings.Join(hints, sGray.Render(" · ")))
}

func (a *todoApp) renderSuggestions() string {
	suggestions := a.getSuggestions()
	var rendered []string
	for i, project := range suggestions {
		if i == a.suggestionIndex%len(suggestions) {
			rendered = append(rendered, sAccent.Render(fmt.Sprintf("#%s", project)))
			continue
		}

		rendered = append(rendered, sGray.Render(fmt.Sprintf("#%s", project)))
	}

	if len(rendered) == 0 {
		return ""
	}

	return fmt.Sprintf("   %s", strings.Join(rendered, "  "))
}
