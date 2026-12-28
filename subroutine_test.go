package basic

import (
	"errors"
	"strings"
	"testing"
)

func TestGoSubResumesAfterEachCall(t *testing.T) {
	checkControlOutput(t, `90 END
10 GOTO 50
20 LET X=X+1
30 RETURN
50 gosub 0020
60 PRINT X
65 GOSUB 20
70 PRINT X
80 GOTO 90
`, " 1.\n 2.\n")
}

func TestGoSubWithLoops(t *testing.T) {
	t.Run("restore nested caller loops on early return", func(t *testing.T) {
		checkControlOutput(t, `10 FOR I=1 TO 2
20 FOR J=1 TO 2
30 GOSUB 100
40 NEXT J
50 NEXT I
60 GOTO 190
100 FOR K=1 TO 3
110 PRINT I*100+J*10+K
120 RETURN
130 NEXT K
190 END
`, " 111.\n 121.\n 211.\n 221.\n")
	})
	t.Run("call within an active loop and return from outside", func(t *testing.T) {
		checkControlOutput(t, `10 FOR I=1 TO 2
20 GOSUB 40
30 GOTO 60
40 PRINT I
50 GOTO 80
60 NEXT I
70 GOTO 90
80 RETURN
90 END
`, " 1.\n 2.\n")
	})
}

func TestEndDuringGoSub(t *testing.T) {
	checkControlOutput(t, "10 GOSUB 90\n20 PRINT \"unreachable\"\n90 END", "")
}

func TestGoSubSourceErrors(t *testing.T) {
	for _, test := range []struct{ statement, message string }{
		{"GOSUB 80", "undefined destination BASIC 80"},
		{"GOSUB", "destination instruction number"},
		{"GOSUB 90.0", "destination instruction number"},
		{"GOSUB 0", "destination instruction number"},
		{"GOSUB 100000", "destination instruction number"},
		{"RETURN 90", "unexpected \"90\" after statement"},
	} {
		t.Run(test.statement, func(t *testing.T) {
			source := "90 END\n10 GOTO 90\n20 " + test.statement
			program, err := Parse("subroutine.bas", strings.NewReader(source))
			var diagnostic *SyntaxError
			if program != nil || !errors.As(err, &diagnostic) || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("Parse = (%v, %v), want source error containing %q", program, err, test.message)
			}
			if diagnostic.Position.Line != 3 || diagnostic.Position.Number != 20 {
				t.Errorf("error at %+v, want physical line 3, BASIC 20", diagnostic.Position)
			}
		})
	}
}

func TestSubroutineRuntimeErrors(t *testing.T) {
	for _, test := range []struct {
		name, source, message string
		number                int
	}{
		{"RETURN without a call", "20 RETURN", "RETURN without an active GOSUB", 20},
		{"RETURN after a completed call", "20 GOSUB 40\n30 RETURN\n40 RETURN", "RETURN without an active GOSUB", 30},
		{"nested calls", "20 GOSUB 40\n30 GOTO 90\n40 GOSUB 60\n50 RETURN\n60 RETURN", "nested GOSUB exceeds the limit of one active call", 40},
		{"recursive call", "20 GOSUB 20", "nested GOSUB exceeds the limit of one active call", 20},
		{"call into inactive loop", "20 GOSUB 40\n30 FOR I=1 TO 2\n40 RETURN\n50 NEXT I", "branch to BASIC 40 enters an inactive FOR loop", 20},
	} {
		t.Run(test.name, func(t *testing.T) {
			program := parseForRun(t, "10 PRINT \"before\"\n"+test.source+"\n90 END")
			for run := 1; run <= 2; run++ {
				var output strings.Builder
				err := program.Run(&output)
				var diagnostic *RuntimeError
				if !errors.As(err, &diagnostic) || diagnostic.Position.Number != test.number || !strings.Contains(err.Error(), test.message) {
					t.Fatalf("run %d: error = %v, want %q at BASIC %d", run, err, test.message, test.number)
				}
				if output.String() != "before\n" {
					t.Errorf("run %d: output = %q, want earlier PRINT only", run, output.String())
				}
			}
		})
	}
}
