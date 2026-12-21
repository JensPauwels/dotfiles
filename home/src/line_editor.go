package main

import (
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// A one-line editor with the vim keys that matter on one line: insert and
// normal mode, h l w b e 0 $ motions, x X D C s S r u, and d/c with a motion.

type editResult int

const (
	editing editResult = iota
	editSaved
	editCancelled
)

type lineEditor struct {
	text     []rune
	cursor   int
	isInsert bool
	pending  string // an operator (d, c) or r, waiting for its next key
	previous []rune // for u
}

var sCursor = lipgloss.NewStyle().Reverse(true)

func newLineEditor(text string, isInsert bool, atEnd bool) *lineEditor {
	editor := &lineEditor{text: []rune(text), isInsert: isInsert}
	if atEnd {
		editor.cursor = len(editor.text)
	}

	editor.clampCursor()
	return editor
}

func (e *lineEditor) String() string { return string(e.text) }

func (e *lineEditor) handleKey(msg tea.KeyMsg) editResult {
	key := msg.String()
	if key == "ctrl+c" {
		return editCancelled
	}

	if key == "enter" {
		return editSaved
	}

	if e.isInsert {
		e.handleInsertKey(msg)
		return editing
	}

	if key == "esc" && e.pending == "" {
		return editSaved
	}

	e.handleNormalKey(msg)
	return editing
}

func (e *lineEditor) handleInsertKey(msg tea.KeyMsg) {
	switch msg.String() {
	case "esc":
		e.isInsert = false
		e.cursor--
		e.clampCursor()
	case "backspace":
		if e.cursor > 0 {
			e.deleteRange(e.cursor-1, e.cursor)
		}
	case "ctrl+w":
		e.deleteRange(e.getWordStartBefore(e.cursor), e.cursor)
	case "ctrl+u":
		e.deleteRange(0, e.cursor)
	case "left":
		e.cursor = max(e.cursor-1, 0)
	case "right":
		e.cursor = min(e.cursor+1, len(e.text))
	case "home":
		e.cursor = 0
	case "end":
		e.cursor = len(e.text)
	default:
		if msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace {
			e.insertRunes(msg.Runes)
		}
	}
}

func (e *lineEditor) handleNormalKey(msg tea.KeyMsg) {
	key := msg.String()
	if e.pending == "r" {
		e.pending = ""
		if msg.Type == tea.KeyRunes && e.cursor < len(e.text) {
			e.saveUndo()
			e.text[e.cursor] = msg.Runes[0]
		}

		return
	}

	if e.pending != "" {
		operator := e.pending
		e.pending = ""
		e.applyOperator(operator, key)
		return
	}

	switch key {
	case "h", "left":
		e.cursor--
	case "l", "right":
		e.cursor++
	case "0", "^", "home":
		e.cursor = 0
	case "$", "end":
		e.cursor = len(e.text)
	case "w", "b", "e":
		e.cursor = e.getMotionTarget(key)
	case "i":
		e.isInsert = true
	case "a":
		e.isInsert = true
		e.cursor++
	case "I":
		e.isInsert = true
		e.cursor = 0
	case "A":
		e.isInsert = true
		e.cursor = len(e.text)
	case "x":
		e.deleteRange(e.cursor, e.cursor+1)
	case "X":
		if e.cursor > 0 {
			e.deleteRange(e.cursor-1, e.cursor)
		}
	case "D":
		e.deleteRange(e.cursor, len(e.text))
	case "C":
		e.deleteRange(e.cursor, len(e.text))
		e.isInsert = true
	case "s":
		e.deleteRange(e.cursor, e.cursor+1)
		e.isInsert = true
	case "S":
		e.deleteRange(0, len(e.text))
		e.isInsert = true
	case "u":
		e.text, e.previous = e.previous, e.text
	case "d", "c", "r":
		e.pending = key
	}

	e.clampCursor()
}

// applyOperator runs d or c over a motion: dw, db, de, d0, d$, dd (cw, cc…).
func (e *lineEditor) applyOperator(operator, motion string) {
	from, to := e.cursor, e.cursor
	switch motion {
	case operator:
		from, to = 0, len(e.text)
	case "w":
		to = e.getMotionTarget("w")
		if operator == "c" {
			to = min(e.getMotionTarget("e")+1, len(e.text))
		}
	case "e":
		to = min(e.getMotionTarget("e")+1, len(e.text))
	case "b":
		from = e.getMotionTarget("b")
	case "0", "^":
		from = 0
	case "$":
		to = len(e.text)
	default:
		return
	}

	e.deleteRange(from, to)
	e.isInsert = operator == "c"
	e.clampCursor()
}

func (e *lineEditor) getMotionTarget(motion string) int {
	n, i := len(e.text), e.cursor
	switch motion {
	case "w":
		for i < n && !unicode.IsSpace(e.text[i]) {
			i++
		}

		for i < n && unicode.IsSpace(e.text[i]) {
			i++
		}
	case "e":
		i++
		for i < n && unicode.IsSpace(e.text[i]) {
			i++
		}

		for i+1 < n && !unicode.IsSpace(e.text[i+1]) {
			i++
		}
	case "b":
		i = e.getWordStartBefore(i)
	}

	return min(i, n)
}

func (e *lineEditor) getWordStartBefore(i int) int {
	for i > 0 && unicode.IsSpace(e.text[i-1]) {
		i--
	}

	for i > 0 && !unicode.IsSpace(e.text[i-1]) {
		i--
	}

	return i
}

func (e *lineEditor) insertRunes(runes []rune) {
	e.saveUndo()
	text := append([]rune{}, e.text[:e.cursor]...)
	text = append(text, runes...)
	e.text = append(text, e.text[e.cursor:]...)
	e.cursor += len(runes)
}

func (e *lineEditor) deleteRange(from, to int) {
	to = min(to, len(e.text))
	if from >= to {
		return
	}

	e.saveUndo()
	e.text = append(append([]rune{}, e.text[:from]...), e.text[to:]...)
	e.cursor = from
}

func (e *lineEditor) saveUndo() { e.previous = append([]rune{}, e.text...) }

// In normal mode the cursor sits on a character, in insert mode between two.
func (e *lineEditor) clampCursor() {
	last := len(e.text)
	if !e.isInsert {
		last = max(len(e.text)-1, 0)
	}

	e.cursor = max(min(e.cursor, last), 0)
}

func (e *lineEditor) render() string {
	before := string(e.text[:e.cursor])
	if e.cursor >= len(e.text) {
		return sText.Render(before) + sCursor.Render(" ")
	}

	at := string(e.text[e.cursor])
	after := string(e.text[e.cursor+1:])
	if e.isInsert {
		return sText.Render(before) + sAccent.Render("▏") + sText.Render(at+after)
	}

	return sText.Render(before) + sCursor.Render(at) + sText.Render(after)
}

// getWordBeforeCursor returns the word the cursor is at the end of, while
// typing it; "" right after a space.
func (e *lineEditor) getWordBeforeCursor() string {
	start := e.cursor
	for start > 0 && !unicode.IsSpace(e.text[start-1]) {
		start--
	}

	return string(e.text[start:e.cursor])
}

func (e *lineEditor) replaceWordBeforeCursor(word string) {
	start := e.cursor - len([]rune(e.getWordBeforeCursor()))
	e.deleteRange(start, e.cursor)
	e.insertRunes([]rune(word))
	if e.cursor == len(e.text) || !unicode.IsSpace(e.text[e.cursor]) {
		e.insertRunes([]rune(" "))
	}
}
