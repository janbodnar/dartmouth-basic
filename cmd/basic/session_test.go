package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestSessionEditSaveAndRun(t *testing.T) {
	const input = "hello\r\n446425\r\nm36-2\r\nbasic\r\ntype\r\n" +
		"40 END\n35 DATA 7\n30 PRINT X\n25 PRINT \"DELETE ME\"\n20 LET X=XY\n10 READ A\n" +
		"RUN\n20 LET X=X+A\n025\t\nLIST\nSAVE\nRUN\nRUN\n"
	const filename = "446425-M36-2.bas"
	const source = "10 READ A\n20 LET X=X+A\n30 PRINT X\n35 DATA 7\n40 END\n"

	directory := t.TempDir()
	var stdout, stderr bytes.Buffer
	if err := runSession(strings.NewReader(input), &stdout, &stderr, directory); err != nil {
		t.Fatal(err)
	}
	if want := filename + ":2:10 (BASIC 20): invalid scalar name \"XY\" (expected a letter with an optional digit)\n"; stderr.String() != want {
		t.Fatalf("session stderr = %q, want %q", stderr.String(), want)
	}

	saved := filepath.Join(directory, filename)
	content, err := os.ReadFile(saved)
	if err != nil || string(content) != source {
		t.Fatalf("saved program = %q, %v, want %q", content, err, source)
	}
	var fileStdout, fileStderr bytes.Buffer
	if status := runCLI([]string{"run", saved}, strings.NewReader("STOP\n"), &fileStdout, &fileStderr); status != 0 ||
		fileStdout.String() != " 7.\n" || fileStderr.Len() != 0 {
		t.Fatalf("saved-file CLI status = %d, stdout = %q, stderr = %q", status, fileStdout.String(), fileStderr.String())
	}

	const login = "USER NO.--\nPROBLEM NO.--\nSYSTEM--\nTYPE OR OLD--\nREADY.\n"
	const runHeader = "446425 M36-2\n"
	const runFooter = "TIME: N SECS.\nREADY.\n"
	record := runHeader + fileStdout.String() + runFooter
	want := login + "READY.\n" + source + record + record
	if got := normalizeSessionTime(stdout.String()); got != want {
		t.Fatalf("session stdout = %q, want %q", got, want)
	}

	stdout.Reset()
	stderr.Reset()
	const reopen = "HELLO\n446425\nM36-2\nOLD\nLIST\nRUN\n"
	if err := runSession(strings.NewReader(reopen), &stdout, &stderr, directory); err != nil {
		t.Fatal(err)
	}
	want = "USER NO.--\nPROBLEM NO.--\nSYSTEM--\nREADY.\n" + source + record
	if got := normalizeSessionTime(stdout.String()); got != want || stderr.Len() != 0 {
		t.Fatalf("reopened session stdout = %q, stderr = %q, want %q and empty stderr", got, stderr.String(), want)
	}
}

func TestSessionStopInterruptsRun(t *testing.T) {
	input, commands := io.Pipe()
	output, records := io.Pipe()
	t.Cleanup(func() {
		commands.CloseWithError(io.ErrClosedPipe)
		output.Close()
	})

	lines := make(chan string, 16)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(output)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
	}()

	var stderr bytes.Buffer
	directory := t.TempDir()
	done := make(chan error, 1)
	go func() {
		err := runSession(input, records, &stderr, directory)
		input.Close()
		records.Close()
		done <- err
	}()

	send := func(text string) {
		t.Helper()
		if _, err := io.WriteString(commands, text); err != nil {
			t.Fatal(err)
		}
	}
	expect := func(want string) {
		t.Helper()
		select {
		case got, ok := <-lines:
			if !ok || got != want {
				t.Fatalf("session record = %q (open = %t), want %q", got, ok, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("timed out waiting for %q", want)
		}
	}

	send("HELLO\n123456\nLOOP\nBASIC\nTYPE\n")
	for _, line := range []string{"USER NO.--", "PROBLEM NO.--", "SYSTEM--", "TYPE OR OLD--", "READY."} {
		expect(line)
	}
	send("10 PRINT \"RUNNING\"\n20 GO TO 20\n30 END\nRUN\n")
	expect("123456 LOOP")
	expect("RUNNING")
	send("stop\n")
	expect("STOPPED")
	expect("READY.")
	send("20\nLIST\nSTOP\n")
	expect("10 PRINT \"RUNNING\"")
	expect("30 END")
	select {
	case err := <-done:
		if err != nil || stderr.Len() != 0 {
			t.Fatalf("session ended with %v, stderr = %q", err, stderr.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("idle STOP did not end the session")
	}
	if line, ok := <-lines; ok {
		t.Errorf("unexpected record after STOP: %q", line)
	}
}

func TestSessionSaveNameAndMissingOld(t *testing.T) {
	directory := t.TempDir()
	var stdout, stderr bytes.Buffer
	const input = "HELLO\n123456\na/b%\nBASIC\nOLD\nTYPE\n10 END\nSAVE\nSTOP\n10 PRINT 99\n"
	if err := runSession(strings.NewReader(input), &stdout, &stderr, directory); err != nil {
		t.Fatal(err)
	}
	const want = "USER NO.--\nPROBLEM NO.--\nSYSTEM--\nTYPE OR OLD--\nTYPE OR OLD--\nREADY.\n"
	saved := filepath.Join(directory, "123456-A%2FB%25.bas")
	if stdout.String() != want || !strings.Contains(stderr.String(), fmt.Sprintf("OLD: open %s:", saved)) {
		t.Fatalf("session stdout = %q, stderr = %q, want %q and missing OLD diagnostic", stdout.String(), stderr.String(), want)
	}
	content, err := os.ReadFile(saved)
	if err != nil || string(content) != "10 END\n" {
		t.Fatalf("saved program = %q, %v, want %q", content, err, "10 END\n")
	}
}

var sessionTiming = regexp.MustCompile(`(?m)^TIME: [0-9]+ SECS\.$`)

func normalizeSessionTime(transcript string) string {
	return sessionTiming.ReplaceAllString(transcript, "TIME: N SECS.")
}
