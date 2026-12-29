package basic

import (
	"slices"
	"strings"
)

// Editor holds the numbered source lines of an interactive program.
type Editor struct {
	lines map[int]string
}

// SetLine inserts or replaces a numbered line. A number without a statement
// deletes that line. Statement validation is deferred until Parse.
func (editor *Editor) SetLine(line string) error {
	lx := lexer{line: line}
	start := lx.skipSpace(0)
	pos := Position{Filename: "<editor>", Line: 1, Column: start + 1}
	number, end, err := parseInstructionNumber(&lx, pos)
	if err != nil {
		return err
	}
	if lx.skipSpace(end) == len(line) {
		delete(editor.lines, number)
		return nil
	}
	if editor.lines == nil {
		editor.lines = make(map[int]string)
	}
	editor.lines[number] = line
	return nil
}

// Source returns the current program in BASIC number order with LF records.
func (editor *Editor) Source() string {
	numbers := make([]int, 0, len(editor.lines))
	for number := range editor.lines {
		numbers = append(numbers, number)
	}
	slices.Sort(numbers)
	var source strings.Builder
	for _, number := range numbers {
		source.WriteString(editor.lines[number])
		source.WriteByte('\n')
	}
	return source.String()
}
