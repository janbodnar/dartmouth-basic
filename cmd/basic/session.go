package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/janbodnar/dartmouth-basic/internal/basic"
)

type loginStage int

const (
	awaitHello loginStage = iota
	awaitUser
	awaitProblem
	awaitSystem
	awaitTypeOrOld
	editing
)

type session struct {
	stdout, stderr io.Writer
	directory      string
	stage          loginStage
	user, problem  string
	editor         basic.Editor
}

type sessionLine struct {
	text string
	err  error
}

type sessionRun struct {
	cancel context.CancelFunc
	done   <-chan runResult
}

type runResult struct {
	elapsed time.Duration
	err     error
}

func runSession(input io.Reader, stdout, stderr io.Writer, directory string) error {
	s := session{stdout: stdout, stderr: stderr, directory: directory}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	lines := readSessionLines(ctx, input)
	var pending []sessionLine
	var active *sessionRun
	for {
		if active != nil {
			select {
			case result := <-active.done:
				active.cancel()
				active = nil
				if err := s.finishRun(result); err != nil {
					return err
				}
			case line, ok := <-lines:
				switch {
				case !ok:
					lines = nil
				case line.err != nil:
					active.cancel()
					<-active.done
					return line.err
				case strings.EqualFold(strings.Trim(line.text, " \t"), "STOP"):
					active.cancel()
				default:
					pending = append(pending, line)
				}
			}
			continue
		}

		var line sessionLine
		if len(pending) > 0 {
			line = pending[0]
			pending[0] = sessionLine{}
			pending = pending[1:]
		} else {
			if lines == nil {
				return nil
			}
			var ok bool
			line, ok = <-lines
			if !ok {
				return nil
			}
			if line.err != nil {
				return line.err
			}
		}

		text := strings.Trim(line.text, " \t")
		command := strings.ToUpper(text)
		switch command {
		case "":
			continue
		case "STOP":
			return nil
		case "HELLO":
			s.stage = awaitUser
			if err := s.say("USER NO.--"); err != nil {
				return err
			}
			continue
		}
		if s.stage != editing {
			if err := s.login(text); err != nil {
				return err
			}
			continue
		}

		var err error
		switch command {
		case "LIST":
			_, err = io.WriteString(stdout, s.editor.Source())
		case "SAVE":
			if saveErr := s.save(); saveErr != nil {
				err = s.report(saveErr)
			}
		case "RUN":
			active, err = s.startRun(ctx)
		default:
			if command[0] >= '0' && command[0] <= '9' {
				if editErr := s.editor.SetLine(line.text); editErr != nil {
					err = s.report(editErr)
				}
			} else {
				err = s.report(fmt.Errorf("unknown session command %q", text))
			}
		}
		if err != nil {
			return err
		}
	}
}

// A separate reader keeps RETURN-terminated input available during RUN.
func readSessionLines(ctx context.Context, input io.Reader) <-chan sessionLine {
	lines := make(chan sessionLine)
	go func() {
		defer close(lines)
		reader := bufio.NewReader(input)
		for {
			line, err := reader.ReadString('\n')
			if err == io.EOF {
				return
			}
			record := sessionLine{text: strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")}
			if err != nil {
				record = sessionLine{err: fmt.Errorf("reading session input: %w", err)}
			}
			select {
			case <-ctx.Done():
				return
			case lines <- record:
			}
			if err != nil {
				return
			}
		}
	}()
	return lines
}

func (s *session) login(response string) error {
	switch s.stage {
	case awaitHello:
		return s.report(errors.New("type HELLO to start a session"))
	case awaitUser:
		if !validUser(response) {
			return s.retry("user number must be six digits", "USER NO.--")
		}
		s.user, s.stage = response, awaitProblem
		return s.say("PROBLEM NO.--")
	case awaitProblem:
		if !validProblem(response) {
			return s.retry("problem number must be one through six printable ASCII characters without spaces", "PROBLEM NO.--")
		}
		s.problem, s.stage = strings.ToUpper(response), awaitSystem
		return s.say("SYSTEM--")
	case awaitSystem:
		// In the manual's OLD exchange the system selection is omitted.
		if strings.EqualFold(response, "OLD") {
			return s.openOld()
		}
		if !strings.EqualFold(response, "BASIC") {
			return s.retry("expected BASIC or OLD", "SYSTEM--")
		}
		s.stage = awaitTypeOrOld
		return s.say("TYPE OR OLD--")
	case awaitTypeOrOld:
		switch strings.ToUpper(response) {
		case "TYPE":
			s.editor, s.stage = basic.Editor{}, editing
			return s.say("READY.")
		case "OLD":
			return s.openOld()
		default:
			return s.retry("expected TYPE or OLD", "TYPE OR OLD--")
		}
	}
	return nil
}

func (s *session) retry(message, prompt string) error {
	if err := s.report(errors.New(message)); err != nil {
		return err
	}
	return s.say(prompt)
}

func (s *session) openOld() error {
	editor, err := s.load()
	if err != nil {
		s.stage = awaitTypeOrOld
		return s.retry(err.Error(), "TYPE OR OLD--")
	}
	s.editor, s.stage = editor, editing
	return s.say("READY.")
}

func (s *session) startRun(ctx context.Context) (*sessionRun, error) {
	program, err := basic.Parse(s.savedFilename(), strings.NewReader(s.editor.Source()))
	if err != nil {
		return nil, s.finishRun(runResult{err: err})
	}

	if err := s.say(s.user + " " + s.problem); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan runResult, 1)
	go func() {
		start := time.Now()
		err := program.RunContext(ctx, s.stdout)
		done <- runResult{elapsed: time.Since(start), err: err}
	}()
	return &sessionRun{cancel: cancel, done: done}, nil
}

func (s *session) finishRun(result runResult) error {
	var err error
	switch {
	case errors.Is(result.err, context.Canceled):
		err = s.say("STOPPED")
	case result.err != nil:
		err = s.report(result.err)
	default:
		seconds := result.elapsed.Round(time.Second) / time.Second
		err = s.say(fmt.Sprintf("TIME: %d SECS.", seconds))
	}
	if err != nil {
		return err
	}
	return s.say("READY.")
}

func (s *session) say(message string) error {
	_, err := fmt.Fprintln(s.stdout, message)
	return err
}

func (s *session) report(err error) error {
	_, writeErr := fmt.Fprintln(s.stderr, err)
	return writeErr
}
