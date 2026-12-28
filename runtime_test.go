package basic

import (
	"bytes"
	"errors"
	"io"
	"math"
	"strings"
	"testing"
)

func parseForRun(t *testing.T, source string) *Program {
	t.Helper()
	program, err := Parse("runtime.bas", strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	return program
}

func TestScalarRun(t *testing.T) {
	program := parseForRun(t, `90 END
20 LET X0 = (7 + 8)/3
10 LET A = A + 1
30 PRINT X0 + A
40 PRINT .123456789, 5.E3 + .005 e + 2, +2 * -3 + 4
50 LET X0 = -2
60 PRINT X0↑3, X0*X0*X0, 2^-3
70 PRINT 2^3^2, -2^2
80 PRINT "done"
`)
	want := " 6.\n .123457        5000.5        -2.\n" +
		" 8.            -8.             .125\n 512.          -4.\ndone\n"
	for run := 1; run <= 2; run++ {
		var output strings.Builder
		if err := program.Run(&output); err != nil {
			t.Fatal(err)
		}
		if output.String() != want {
			t.Errorf("run %d wrote %q, want %q", run, output.String(), want)
		}
	}
}

func TestRuntimeArithmeticErrors(t *testing.T) {
	for _, test := range []struct {
		expression string
		want       string
	}{
		{"1/-0", "division by zero"},
		{"0^0", "zero raised to a nonpositive power"},
		{"0^-1", "zero raised to a nonpositive power"},
		{"1E309", "value out of range"},
		{"1E308 + 1E308", "out of range"},
		{"10^310", "out of range"},
		{"1E-400", "underflows to zero"},
		{"1E-300 / 1E100", "underflows to zero"},
		{"2^-2000", "underflows to zero"},
	} {
		t.Run(test.expression, func(t *testing.T) {
			program := parseForRun(t, "30 END\n10 PRINT \"before\"\n20 PRINT 2, "+test.expression)
			var output strings.Builder
			err := program.Run(&output)
			var runtimeError *RuntimeError
			if !errors.As(err, &runtimeError) || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Run error = %v, want runtime error containing %q", err, test.want)
			}
			if runtimeError.Position.Line != 3 || runtimeError.Position.Number != 20 {
				t.Errorf("error location = %+v, want physical line 3, BASIC 20", runtimeError.Position)
			}
			if output.String() != "before\n" {
				t.Errorf("output = %q, want earlier PRINT only", output.String())
			}
		})
	}
}

func TestEvaluateFloat64(t *testing.T) {
	for _, test := range []struct {
		literal string
		want    float64
	}{
		{".123456789", .123456789},
		{"5E-324", math.SmallestNonzeroFloat64},
		{"0E-400", 0},
	} {
		got, err := (evaluator{}).evaluate(Number{Literal: test.literal})
		if got != test.want || err != nil {
			t.Errorf("evaluate(%q) = %g, %v, want %g", test.literal, got, err, test.want)
		}
	}
}

func TestRuntimeWriteError(t *testing.T) {
	broken := errors.New("writer failed")
	program := parseForRun(t, "10 PRINT 1\n20 PRINT 2\n30 PRINT 3\n40 END")
	for _, failure := range []struct {
		name      string
		writeErr  error
		expectErr error
	}{
		{"explicit error", broken, broken},
		{"short write", nil, io.ErrShortWrite},
	} {
		t.Run(failure.name, func(t *testing.T) {
			output := &failingPrintWriter{err: failure.writeErr}
			err := program.Run(output)
			var runtimeError *RuntimeError
			if !errors.Is(err, failure.expectErr) || !errors.As(err, &runtimeError) || runtimeError.Position.Number != 20 {
				t.Fatalf("Run error = %v, want %v on BASIC 20", err, failure.expectErr)
			}
			if output.String() != " 1.\n" || output.calls != 2 {
				t.Errorf("output = %q after %d writes, want first PRINT and two writes", output.String(), output.calls)
			}
		})
	}
}

type failingPrintWriter struct {
	bytes.Buffer
	calls int
	err   error
}

func (writer *failingPrintWriter) WriteString(text string) (int, error) {
	writer.calls++
	if writer.calls > 1 {
		return 0, writer.err
	}
	return writer.Buffer.WriteString(text)
}
