package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "program")
	if err := os.WriteFile(path, []byte("20 END\n10 PRINT 1"), 0600); err != nil {
		t.Fatal(err)
	}
	lateSyntax := filepath.Join(dir, "late-syntax.bas")
	if err := os.WriteFile(lateSyntax, []byte("10 PRINT 1\n20 PRINT *2\n30 END"), 0600); err != nil {
		t.Fatal(err)
	}
	lateRuntime := filepath.Join(dir, "late-runtime.bas")
	if err := os.WriteFile(lateRuntime, []byte("10 PRINT 1\n20 LET A=1/0\n30 END"), 0600); err != nil {
		t.Fatal(err)
	}
	missingTarget := filepath.Join(dir, "missing-target.bas")
	if err := os.WriteFile(missingTarget, []byte("10 PRINT 1\n20 IF 1=2 THEN 99\n30 END"), 0600); err != nil {
		t.Fatal(err)
	}
	unpairedLoop := filepath.Join(dir, "unpaired-loop.bas")
	if err := os.WriteFile(unpairedLoop, []byte("10 PRINT 1\n20 FOR I=1 TO 5\n30 END"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name string
		args []string
		code int
		out  string
		diag string
	}{
		{"no command", nil, 2, "", "usage: basic run FILE"},
		{"wrong command", []string{"list", path}, 2, "", "usage: basic run FILE"},
		{"missing operand", []string{"run"}, 2, "", "usage: basic run FILE"},
		{"extra operand", []string{"run", path, "extra"}, 2, "", "usage: basic run FILE"},
		{"missing file", []string{"run", filepath.Join(dir, "missing.bas")}, 1, "", "missing.bas"},
		{"read failure", []string{"run", dir}, 1, "", "reading source"},
		{"valid with suffix", []string{"run", "../../testdata/adaptations/assignment.bas"}, 0, " 5.\n", ""},
		{"valid without suffix", []string{"run", path}, 0, " 1.\n", ""},
		{"unit step sum", []string{"run", "../../testdata/original/sum.bas"}, 0, " 15.\n", ""},
		{"step two sum", []string{"run", "../../testdata/original/sum-step2.bas"}, 0, " 9.\n", ""},
		{"May logarithm example", []string{"run", "../../testdata/transcriptions/logarithms.bas"}, 0, "AVERAGE OF 100 LOGS\n 1.5797\n", ""},
		{"invalid source", []string{"run", "../../testdata/invalid/end-before-print.bas"}, 1, "", "end-before-print.bas:2:1 (BASIC 20)"},
		{"late syntax error", []string{"run", lateSyntax}, 1, "", "late-syntax.bas:2:10 (BASIC 20)"},
		{"late runtime error", []string{"run", lateRuntime}, 1, " 1.\n", "late-runtime.bas:2:1 (BASIC 20): division by zero"},
		{"undefined branch", []string{"run", missingTarget}, 1, "", "missing-target.bas:2:1 (BASIC 20): undefined destination BASIC 99"},
		{"unpaired loop", []string{"run", unpairedLoop}, 1, "", "unpaired-loop.bas:2:1 (BASIC 20): FOR I without NEXT"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(test.args, &stdout, &stderr)
			got := stderr.String()
			if code != test.code || (test.diag == "" && got != "") || !strings.Contains(got, test.diag) {
				t.Errorf("run(%q) = %d, stderr %q; want %d with diagnostic %q", test.args, code, got, test.code, test.diag)
			}
			if stdout.String() != test.out {
				t.Errorf("stdout = %q, want %q", stdout.String(), test.out)
			}
		})
	}
}

func TestRunOutputError(t *testing.T) {
	var stderr bytes.Buffer
	code := run([]string{"run", "../../testdata/adaptations/assignment.bas"}, failedOutput{}, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), "(BASIC 20): writing PRINT output: unwritable") {
		t.Errorf("run = %d, stderr %q, want status 1 and PRINT write diagnostic", code, stderr.String())
	}
}

func TestRunData(t *testing.T) {
	for _, test := range []struct {
		name, source, out, diag string
		code                    int
	}{
		{"exhausted", "10 READ A\n20 PRINT A\n30 GO TO 10\n40 DATA 1\n50 END", " 1.\n", "", 0},
		{"incomplete", "10 PRINT 1\n20 READ A,B\n30 DATA 2\n40 END", " 1.\n", "(BASIC 20): out of DATA", 1},
		{"over limit", "10 PRINT 1\n20 DATA " + strings.Repeat("1,", 200) + "1\n30 END", "", "(BASIC 20): program exceeds the limit of 200 DATA values", 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "data.bas")
			if err := os.WriteFile(path, []byte(test.source), 0600); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			code := run([]string{"run", path}, &stdout, &stderr)
			if code != test.code || stdout.String() != test.out {
				t.Errorf("status = %d, stdout = %q, want %d and %q", code, stdout.String(), test.code, test.out)
			}
			if got := stderr.String(); (test.diag == "" && got != "") || !strings.Contains(got, test.diag) {
				t.Errorf("stderr = %q, want diagnostic %q", got, test.diag)
			}
		})
	}
}

func TestRunArrays(t *testing.T) {
	for _, test := range []struct {
		name, source, out, diag string
		code                    int
	}{
		{"indexed READ and LET", "10 READ A(0),B(1,2)\n20 LET A(1)=A(0)+B(1,2)\n30 PRINT A(1)\n40 DATA 2,3\n50 DIM B(1,2)\n60 END", " 5.\n", "", 0},
		{"invalid declaration", "10 PRINT 1\n20 DIM A(-1)\n30 END", "", "(BASIC 20): DIM bound must be a nonnegative integer literal", 1},
		{"out of bounds", "10 PRINT 1\n20 PRINT A(11)\n30 END", " 1.\n", "(BASIC 20): array A subscript 1 (11)", 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "arrays.bas")
			if err := os.WriteFile(path, []byte(test.source), 0600); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			code := run([]string{"run", path}, &stdout, &stderr)
			if code != test.code || stdout.String() != test.out {
				t.Errorf("status = %d, stdout = %q, want %d and %q", code, stdout.String(), test.code, test.out)
			}
			if got := stderr.String(); (test.diag == "" && got != "") || !strings.Contains(got, test.diag) {
				t.Errorf("stderr = %q, want diagnostic %q", got, test.diag)
			}
		})
	}
}

func TestRunSubroutines(t *testing.T) {
	for _, test := range []struct {
		name, source, out, diag string
		code                    int
	}{
		{"resumes after call", "10 GOSUB 40\n20 PRINT X\n30 GOTO 60\n40 LET X=5\n50 RETURN\n60 END", " 5.\n", "", 0},
		{"undefined call", "10 PRINT 1\n20 GOSUB 40\n30 END", "", "(BASIC 20): undefined destination BASIC 40", 1},
		{"unmatched return", "10 PRINT 1\n20 RETURN\n30 END", " 1.\n", "(BASIC 20): RETURN without an active GOSUB", 1},
		{"nested call", "10 PRINT 1\n20 GOSUB 30\n30 GOSUB 40\n40 RETURN\n50 END", " 1.\n", "(BASIC 30): nested GOSUB", 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "subroutine.bas")
			if err := os.WriteFile(path, []byte(test.source), 0600); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			code := run([]string{"run", path}, &stdout, &stderr)
			if code != test.code || stdout.String() != test.out {
				t.Errorf("status = %d, stdout = %q, want %d and %q", code, stdout.String(), test.code, test.out)
			}
			if got := stderr.String(); (test.diag == "" && got != "") || !strings.Contains(got, test.diag) {
				t.Errorf("stderr = %q, want diagnostic %q", got, test.diag)
			}
		})
	}
}

type failedOutput struct{}

func (failedOutput) Write([]byte) (int, error) {
	return 0, errors.New("unwritable")
}
