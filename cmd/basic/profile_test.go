package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunReconstructedMayOperations(t *testing.T) {
	const source = `10 DIM A(0)
20 READ A(0)
30 FOR I=1 TO 2
40 GOSUB 120
50 NEXT I
60 IF A(0)=5 THEN 80
70 GO TO 160
80 reM "unclosed quote, STOP; INPUT A$ goes here
85 REM
90 PRINT A(0)
100 GOTO 160
120 LET A(0)=FNA(A(0))
130 RETURN
140 DEF FNA(X)=X+1
150 DATA 3
160 END
`
	status, stdout, stderr := runProfileProgram(t, source)
	if status != 0 || stdout != " 5.\n" || stderr != "" {
		t.Errorf("status = %d, stdout = %q, stderr = %q; want successful output of 5", status, stdout, stderr)
	}
}

func TestRunEditionBoundaries(t *testing.T) {
	for _, test := range []struct{ name, source, diagnostic string }{
		{"numbered STOP", "20 STOP", "(BASIC 20): unknown statement \"STOP\""},
		{"terminal STOP in saved file", "STOP", ":2:1: expected a BASIC instruction number"},
		{"INPUT", "20 INPUT A", "(BASIC 20): unknown statement \"INPUT\""},
		{"string assignment", "20 LET A$=\"TEXT\"", "(BASIC 20): unexpected character '$'"},
		{"packed PRINT", "20 PRINT A;B", "(BASIC 20): unexpected character ';'"},
		{"digit-suffixed FOR counter", "20 FOR A1=1 TO 1", "(BASIC 20): FOR and NEXT require a single-letter counter"},
		{"REM requires a whole keyword", "20 REMARK", "(BASIC 20): unknown statement \"REMARK\""},
		{"RND requires a dummy argument", "20 PRINT RND()", "(BASIC 20): expected a formula operand"},
	} {
		t.Run(test.name, func(t *testing.T) {
			status, stdout, stderr := runProfileProgram(t, "10 PRINT 1\n"+test.source+"\n30 END\n")
			if status != 1 || stdout != "" || !strings.Contains(stderr, test.diagnostic) {
				t.Errorf("status = %d, stdout = %q, stderr = %q; want a source error containing %q", status, stdout, stderr, test.diagnostic)
			}
		})
	}
}

func TestRunIntAndRnd(t *testing.T) {
	const source = `10 PRINT INT(-7.8)
20 LET A=RND(DUMMY)
30 LET B=RND(1)
40 IF A<0 THEN 100
50 IF A>=1 THEN 100
60 IF B<0 THEN 100
70 IF B>=1 THEN 100
75 IF A=B THEN 100
80 PRINT A
85 PRINT B
90 GO TO 110
100 PRINT "RND check failed"
110 END
`
	var firstOutput string
	for _, argument := range []string{"0", "0", "RND(0)"} {
		status, stdout, stderr := runProfileProgram(t, strings.Replace(source, "DUMMY", argument, 1))
		if status != 0 || stderr != "" || !strings.HasPrefix(stdout, "-7.\n") || strings.Contains(stdout, "RND check failed") || strings.Count(stdout, "\n") != 3 {
			t.Fatalf("RND(%s): status = %d, stdout = %q, stderr = %q", argument, status, stdout, stderr)
		}
		if firstOutput == "" {
			firstOutput = stdout
		}
		if stdout != firstOutput {
			t.Errorf("RND(%s): stdout = %q, want %q", argument, stdout, firstOutput)
		}
	}
}

func runProfileProgram(t *testing.T, source string) (int, string, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "profile.bas")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	status := run([]string{"run", path}, &stdout, &stderr)
	return status, stdout.String(), stderr.String()
}
