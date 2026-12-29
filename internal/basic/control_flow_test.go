package basic

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestComparisons(t *testing.T) {
	for _, test := range []struct {
		operator, taken, untaken string
	}{
		{"=", "2", "3"},
		{"<", "1", "2"},
		{">", "3", "2"},
		{"<=", "2", "3"},
		{">=", "2", "1"},
		{"<>", "1", "2"},
		{"≤", "2", "3"},
		{"≥", "2", "1"},
		{"≠", "1", "2"},
	} {
		t.Run(test.operator, func(t *testing.T) {
			source := "10 IF (" + test.taken + "+1)*2 " + test.operator + " 6 THEN 0030\n" +
				"20 PRINT \"missed first branch\"\n" +
				"30 IF " + test.untaken + " " + test.operator + " 2 THEN 50\n" +
				"40 PRINT \"ok\"\n50 END"
			checkControlOutput(t, source, "ok\n")
		})
	}
}

func TestGoTo(t *testing.T) {
	checkControlOutput(t, `60 END
40 go to 10
20 LET X=X+1
50 PRINT "unreachable"
10 IF X=3 THEN 60
30 PRINT X
`, " 1.\n 2.\n 3.\n")
	checkControlOutput(t, "10 goto 30\n20 PRINT 1\n30 END", "")
}

func TestControlFlowValidation(t *testing.T) {
	for _, test := range []struct {
		name, source, message string
		line, number          int
	}{
		{"missing GO TO target", "90 END\n10 GO TO 80", "undefined destination BASIC 80", 2, 10},
		{"untaken missing target", "10 IF 1=2 THEN 80\n90 END", "undefined destination BASIC 80", 1, 10},
		{"missing THEN", "10 IF 1=2 90\n90 END", "expected THEN", 1, 10},
		{"missing relation", "10 IF 1 THEN 90\n90 END", "expected a comparison", 1, 10},
		{"chained comparison", "10 IF 1<2<3 THEN 90\n90 END", "expected THEN", 1, 10},
		{"incomplete GO", "10 GO 90\n90 END", "expected TO", 1, 10},
		{"fractional target", "10 GOTO 90.0\n90 END", "destination instruction number", 1, 10},
		{"exponent target", "10 GOTO 9E1\n90 END", "destination instruction number", 1, 10},
		{"zero target", "10 GOTO 0\n90 END", "destination instruction number", 1, 10},
		{"large target", "10 GOTO 100000\n90 END", "destination instruction number", 1, 10},
		{"missing target", "10 IF 1=1 THEN\n90 END", "destination instruction number", 1, 10},
		{"nonletter counter", "10 FOR I0=1 TO 5\n90 END", "single-letter counter", 1, 10},
		{"missing NEXT counter", "10 FOR I=1 TO 5\n20 NEXT\n90 END", "single-letter counter", 2, 20},
		{"missing equals", "10 FOR I 1 TO 5\n90 END", "expected '='", 1, 10},
		{"missing TO", "10 FOR I=1 STEP 2\n90 END", "expected TO", 1, 10},
		{"missing STEP formula", "10 FOR I=1 TO 5 STEP\n90 END", "expected a formula operand", 1, 10},
		{"missing NEXT", "90 END\n10 FOR I=1 TO 5", "FOR I without NEXT", 2, 10},
		{"missing FOR", "90 END\n10 NEXT I", "NEXT I without FOR", 2, 10},
		{"crossed loops", "10 FOR I=1 TO 5\n20 FOR J=1 TO 5\n30 NEXT I\n40 NEXT J\n90 END", "NEXT I does not match FOR J at BASIC 20", 3, 30},
		{"duplicate active counter", "10 FOR I=1 TO 5\n20 FOR I=1 TO 5\n30 NEXT I\n40 NEXT I\n90 END", "already used", 2, 20},
	} {
		t.Run(test.name, func(t *testing.T) {
			program, err := Parse("control.bas", strings.NewReader(test.source))
			var diagnostic *SyntaxError
			if program != nil || !errors.As(err, &diagnostic) || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("Parse = (%v, %v), want source error containing %q", program, err, test.message)
			}
			if diagnostic.Position.Line != test.line || diagnostic.Position.Number != test.number {
				t.Errorf("error at %+v, want physical line %d, BASIC %d", diagnostic.Position, test.line, test.number)
			}
		})
	}
}

func TestSummationTraces(t *testing.T) {
	for _, test := range []struct{ file, trace string }{
		{"sum.bas", " 1.\n 3.\n 6.\n 10.\n 15.\n 15.\n"},
		{"sum-step2.bas", " 1.\n 4.\n 9.\n 9.\n"},
	} {
		t.Run(test.file, func(t *testing.T) {
			source, err := os.ReadFile("../../testdata/original/" + test.file)
			if err != nil {
				t.Fatal(err)
			}
			// Observe the accumulator after each addition in the original loop.
			traced := strings.Replace(string(source), "40 NEXT", "35 PRINT S\n40 NEXT", 1)
			checkControlOutput(t, traced, test.trace)
		})
	}
}

func TestForTraversal(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{"nested and sorted", `80 END
70 PRINT I
60 NEXT I
30 FOR J=1 TO I
50 NEXT J
10 LET B=1
20 FOR I=B TO (B+1)
40 PRINT I*10+J
`, " 11.\n 21.\n 22.\n 2.\n"},
		{"formula step and cached bounds", `10 LET B=1
20 LET D=.5
30 FOR I=B/2 TO B+D STEP D/2
40 LET B=0
50 LET D=0
60 PRINT I
70 NEXT I
80 PRINT I
90 END
`, " .5\n .75\n 1.\n 1.25\n 1.5\n 1.5\n"},
		{"descending and nonreached limit", `10 FOR I=5 TO 0 STEP -2
20 PRINT I
30 NEXT I
40 PRINT I
90 END
`, " 5.\n 3.\n 1.\n 1.\n"},
		{"empty loops skip bodies and nested init", `10 FOR I=2 TO -2
20 FOR J=1/0 TO 2
30 PRINT "unreachable"
40 NEXT J
50 NEXT I
60 PRINT I
70 FOR I=2 TO 3 STEP -1
80 NEXT I
90 PRINT I
100 END
`, " 1.\n 3.\n"},
		{"equal bounds run once", "10 FOR I=2 TO 2\n20 PRINT I\n30 NEXT I\n40 PRINT I\n90 END", " 2.\n 2.\n"},
		{"transfer to outer NEXT", `10 FOR I=1 TO 2
20 FOR J=1 TO 3
30 IF J=2 THEN 60
40 PRINT 10*I+J
50 NEXT J
60 NEXT I
90 END
`, " 11.\n 21.\n"},
		{"return to FOR restarts it", `10 FOR I=1 TO 2
20 LET C=C+1
30 IF C=1 THEN 10
40 PRINT I
50 NEXT I
90 END
`, " 1.\n 2.\n"},
		{"untaken branch into loop", "10 IF 1=2 THEN 30\n20 FOR I=1 TO 1\n30 PRINT I\n40 NEXT I\n90 END", " 1.\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			checkControlOutput(t, test.source, test.want)
		})
	}
}

func TestControlFlowRuntimeErrors(t *testing.T) {
	for _, test := range []struct {
		name, source, message string
		number                int
	}{
		{"zero step", "20 FOR I=1 TO 3 STEP 2-2\n30 NEXT I", "FOR STEP must be nonzero", 20},
		{"bound evaluation", "20 FOR I=1 TO 3/0\n30 NEXT I", "division by zero", 20},
		{"comparison evaluation", "20 IF 1=2/0 THEN 90", "division by zero", 20},
		{"rounded step", "20 FOR I=1E20 TO 2E20 STEP 1\n30 NEXT I", "STEP does not advance", 30},
		{"enter loop body", "20 GOTO 40\n30 FOR I=1 TO 3\n40 PRINT I\n50 NEXT I", "enters an inactive FOR loop", 20},
		{"enter at NEXT", "20 IF 1=1 THEN 40\n30 FOR I=1 TO 3\n40 NEXT I", "enters an inactive FOR loop", 20},
	} {
		t.Run(test.name, func(t *testing.T) {
			program := parseForRun(t, "10 PRINT \"before\"\n"+test.source+"\n90 END")
			var output strings.Builder
			err := program.Run(&output)
			var diagnostic *RuntimeError
			if !errors.As(err, &diagnostic) || diagnostic.Position.Number != test.number || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("Run error = %v, want %q at BASIC %d", err, test.message, test.number)
			}
			if output.String() != "before\n" {
				t.Errorf("output = %q, want earlier PRINT only", output.String())
			}
		})
	}
}

func checkControlOutput(t *testing.T, source, want string) {
	t.Helper()
	program := parseForRun(t, source)
	for run := 1; run <= 2; run++ {
		var output strings.Builder
		if err := program.Run(&output); err != nil {
			t.Fatal(err)
		}
		if output.String() != want {
			t.Fatalf("run %d wrote %q, want %q", run, output.String(), want)
		}
	}
}
