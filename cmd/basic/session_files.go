package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/janbodnar/dartmouth-basic/internal/basic"
)

func validUser(user string) bool {
	return len(user) == 6 && strings.Trim(user, "0123456789") == ""
}

func validProblem(problem string) bool {
	if len(problem) == 0 || len(problem) > 6 {
		return false
	}
	for i := range len(problem) {
		if problem[i] < '!' || problem[i] > '~' {
			return false
		}
	}
	return true
}

func (s *session) savedFilename() string {
	return s.user + "-" + url.PathEscape(s.problem) + ".bas"
}

func (s *session) load() (basic.Editor, error) {
	path := filepath.Join(s.directory, s.savedFilename())
	source, err := os.ReadFile(path)
	if err != nil {
		return basic.Editor{}, fmt.Errorf("OLD: %w", err)
	}

	var editor basic.Editor
	for i, line := range strings.Split(string(source), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.Trim(line, " \t") == "" {
			continue
		}
		if err := editor.SetLine(line); err != nil {
			return basic.Editor{}, fmt.Errorf("OLD %s at physical line %d: %w", path, i+1, err)
		}
	}
	return editor, nil
}

func (s *session) save() error {
	filename := s.savedFilename()
	file, err := os.CreateTemp(s.directory, "."+filename+".*")
	if err != nil {
		return fmt.Errorf("SAVE: %w", err)
	}
	defer os.Remove(file.Name())

	_, writeErr := file.WriteString(s.editor.Source())
	closeErr := file.Close()
	if writeErr != nil {
		return fmt.Errorf("SAVE: %w", writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("SAVE: %w", closeErr)
	}
	if err := os.Rename(file.Name(), filepath.Join(s.directory, filename)); err != nil {
		return fmt.Errorf("SAVE: %w", err)
	}
	return nil
}
