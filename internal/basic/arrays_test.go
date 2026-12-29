package basic

import (
	"errors"
	"strings"
	"testing"
)

func TestIndexedReadLetAndPrint(t *testing.T) {
	checkControlOutput(t, `100 END
90 DIM A(12), M(2,3)
10 PRINT M(2,3)+A(12)+B(10)+C(10,10)
20 READ I, A(0), A(I), M(2,3), M(1,2), A
30 LET B(10)=A(A(0))
35 LET C(10,10)=B(10)+M(1,2)
40 LET M(0,0)=FNA(2)+A
50 PRINT M(0,0)
55 PRINT C(10,10)
60 PRINT M(0,3)+M(2,0)
65 DEF FNA(A)=M(A,3)+A(12)+A
70 GO TO 100
80 DATA 12,12,5,7,9,11
`, " 0.\n 25.\n 14.\n 0.\n")
}

func TestArrayStorageLimit(t *testing.T) {
	checkControlOutput(t, `10 DIM A(30,46), B(31)
20 LET A(30,46)=3
30 LET B(31)=4
40 PRINT A(30,46)+B(31)+C(10)
50 END
`, " 7.\n")
	checkControlOutput(t, "10 DIM Z(1499)\n20 LET Z(1499)=1\n30 PRINT Z(1499)\n40 END", " 1.\n")
	checkControlOutput(t, "10 DIM Z(0), Q(0,0)\n20 READ Z(0),Q(0,0)\n30 PRINT Z(0)+Q(0,0)\n40 DATA 9,7\n50 END", " 16.\n")
}

func TestArraySourceErrors(t *testing.T) {
	for _, test := range []struct {
		name, source, message string
		line, number          int
	}{
		{"missing bound", "10 DIM A()", "nonnegative integer literal", 1, 10},
		{"negative bound", "10 DIM A(-1)", "nonnegative integer literal", 1, 10},
		{"fractional bound", "10 DIM A(2.5)", "nonnegative integer literal", 1, 10},
		{"expression bound", "10 DIM A(2+1)", "expected ')' after DIM bounds", 1, 10},
		{"three bounds", "10 DIM A(1,2,3)", "one or two bounds", 1, 10},
		{"three subscripts", "10 PRINT A(1,2,3)", "one or two subscripts", 1, 10},
		{"array name", "10 READ X2(1)", "single letter", 1, 10},
		{"declaration name", "10 DIM X2(1)", "single-letter array name", 1, 10},
		{"duplicate", "20 DIM A(1)\n10 DIM A(2)", "duplicate DIM", 1, 20},
		{"declared rank mismatch", "20 DIM A(1,2)\n10 PRINT A(1)", "requires 2 subscripts", 2, 10},
		{"implicit rank mismatch", "10 LET A(1)=0\n20 PRINT A(1,0)", "requires 1 subscripts", 2, 20},
		{"bound too large", "10 DIM A(999999999)", "exceeds 1500 elements", 1, 10},
		{"product too large", "10 DIM A(30,49)", "exceeds 1500 elements", 1, 10},
		{"aggregate declared", "10 DIM A(1499)\n20 DIM B(0)", "exceeds 1500 elements", 2, 20},
		{"aggregate implicit", "10 PRINT A(0)\n20 DIM B(1489)", "exceeds 1500 elements", 1, 10},
	} {
		t.Run(test.name, func(t *testing.T) {
			program, err := Parse("arrays.bas", strings.NewReader(test.source+"\n99 END"))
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

func TestArrayBoundsErrors(t *testing.T) {
	for _, test := range []struct{ statement, diagnostic string }{
		{"LET A(-1)=12", "subscript 1 (-1) must be an integer in 0 through 10"},
		{"READ B(1,4)", "subscript 2 (4) must be an integer in 0 through 3"},
		{"PRINT 2, A(11)", "subscript 1 (11) must be an integer in 0 through 10"},
		{"PRINT B(2,3)", "subscript 1 (2) must be an integer in 0 through 1"},
		{"PRINT B(1,1.5)", "subscript 2 (1.5) must be an integer in 0 through 3"},
		{"PRINT B(1E40,1)", "subscript 1 (1e+40) must be an integer in 0 through 1"},
		{"READ A(1/0)", "division by zero"},
	} {
		t.Run(test.statement, func(t *testing.T) {
			source := "10 PRINT 1\n20 " + test.statement + "\n30 DIM B(1,3)\n40 DATA 5\n50 END"
			program := parseForRun(t, source)
			var output strings.Builder
			err := program.Run(&output)
			var diagnostic *RuntimeError
			if !errors.As(err, &diagnostic) || diagnostic.Position.Number != 20 || !strings.Contains(err.Error(), test.diagnostic) {
				t.Fatalf("Run error = %v, want %q at BASIC 20", err, test.diagnostic)
			}
			if output.String() != " 1.\n" {
				t.Errorf("output = %q, want earlier PRINT only", output.String())
			}
		})
	}
}
