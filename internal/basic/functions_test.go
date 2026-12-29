package basic

import (
	"errors"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestMathFunctions(t *testing.T) {
	checkControlOutput(t, `10 LET P=4*ATN(1)
20 IF ABS(SIN(P/2)-1)>1E-12 THEN 100
30 IF COS(0)<>1 THEN 100
40 IF ABS(TAN(P/4)-1)>1E-12 THEN 100
50 IF ABS(ATN(1)-.785398163)>1E-9 THEN 100
60 IF ABS(LOG(EXP(2))-2)>1E-12 THEN 100
65 IF EXP(0)<>1 THEN 100
70 IF LOG(1)<>0 THEN 100
80 LET X=-SQR(-4)
85 IF ABS(X)<>2 THEN 100
90 PRINT X^3
92 PRINT X*X*X
94 PRINT INT(7.8)
96 PRINT INT(-7.8)
98 GO TO 110
100 PRINT "function mismatch"
110 END
`, " 8.\n-8.\n 7.\n-7.\n")
}

func TestDefScopeAndForwardCalls(t *testing.T) {
	checkControlOutput(t, `90 END
80 DEF FNB(Y1)=Y1+X+P
75 DEF FNA(X)=FNB(X+1)+X
10 LET X=20
15 LET P=3
20 PRINT fna(2)
30 LET P=6
40 PRINT FNA(FNA(1))
50 PRINT X
60 GOTO 90
`, " 28.\n 85.\n 20.\n")
	checkControlOutput(t, `10 FOR I=FNA(1) TO FNA(3) STEP FNA(2)
20 PRINT I
30 NEXT I
40 DEF FNA(X)=X
50 END
`, " 1.\n 3.\n")
}

func TestFunctionSourceErrors(t *testing.T) {
	for _, test := range []struct {
		source, message string
		number          int
	}{
		{"10 DEF FNA1(X)=X", "function name from FNA through FNZ", 10},
		{"10 DEF LOG(X)=X", "function name from FNA through FNZ", 10},
		{"10 DEF FNA(X,Y)=X", "single DEF parameter", 10},
		{"10 DEF FNA(X) X", "expected '='", 10},
		{"10 PRINT LOG", "expected '('", 10},
		{"10 PRINT RND()", "expected a formula operand", 10},
		{"10 PRINT SIN(1,2)", "single function argument", 10},
		{"10 PRINT FNA(1)", "undefined function FNA", 10},
		{"10 DEF FNA(X)=FNZ(X)", "undefined function FNZ", 10},
		{"20 DEF FNA(Y)=Y\n10 DEF FNA(X)=X", "duplicate DEF for FNA", 20},
	} {
		t.Run(test.source, func(t *testing.T) {
			program, err := Parse("functions.bas", strings.NewReader(test.source+"\n90 END"))
			var diagnostic *SyntaxError
			if program != nil || !errors.As(err, &diagnostic) || diagnostic.Position.Number != test.number || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("Parse = (%v, %v), want source error containing %q at BASIC %d", program, err, test.message, test.number)
			}
		})
	}
}

func TestFunctionRuntimeErrors(t *testing.T) {
	for _, test := range []struct{ formula, message string }{
		{"LOG(0)", "LOG requires a positive argument"},
		{"LOG(-1)", "LOG requires a positive argument"},
		{"EXP(1000)", "EXP result is out of range"},
		{"EXP(-1000)", "EXP result underflows to zero"},
		{"FNA(-1)", "FNA: LOG requires a positive argument"},
		{"FNB(1)", "recursive call to FNB"},
	} {
		t.Run(test.formula, func(t *testing.T) {
			source := "10 PRINT \"before\"\n20 PRINT 2," + test.formula + `
30 DEF FNA(X)=LOG(X)
40 DEF FNB(X)=FNC(X)
50 DEF FNC(Y)=FNB(Y)
90 END
`
			program := parseForRun(t, source)
			var output strings.Builder
			err := program.Run(&output)
			var diagnostic *RuntimeError
			if !errors.As(err, &diagnostic) || diagnostic.Position.Number != 20 || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("Run error = %v, want %q at BASIC 20", err, test.message)
			}
			if output.String() != "before\n" {
				t.Errorf("output = %q, want earlier PRINT only", output.String())
			}
		})
	}
}

func TestRnd(t *testing.T) {
	const source = `10 LET A=RND(ARGUMENT)
20 LET B=FNA(0)
30 IF A<0 THEN 90
40 IF A>=1 THEN 90
50 IF B<0 THEN 90
60 IF B>=1 THEN 90
65 IF A=B THEN 90
70 PRINT A
75 PRINT B
80 GO TO 99
85 DEF FNA(X)=RND(X)
90 PRINT "invalid RND sequence"
99 END
`
	var want string
	for _, argument := range []string{"0", "-100", "1/0", "RND(0)"} {
		program := parseForRun(t, strings.Replace(source, "ARGUMENT", argument, 1))
		for run := 1; run <= 2; run++ {
			var output strings.Builder
			if err := program.Run(&output); err != nil {
				t.Fatal(err)
			}
			got := output.String()
			if strings.Contains(got, "invalid") {
				t.Fatalf("RND(%s), run %d: %s", argument, run, got)
			}
			if want == "" {
				want = got
			}
			if got != want {
				t.Errorf("RND(%s), run %d: output = %q, want %q", argument, run, got, want)
			}
		}
	}
}

func TestLogarithmExample(t *testing.T) {
	source, err := os.ReadFile("../../testdata/transcriptions/logarithms.bas")
	if err != nil {
		t.Fatal(err)
	}
	checkControlOutput(t, string(source), "AVERAGE OF 100 LOGS\n 1.5797\n")

	var mean float64
	for n := 1; n <= 100; n++ {
		mean += math.Log10(float64(n)) / 100
	}
	if math.Abs(mean-1.5797000365) > 5e-11 {
		t.Fatalf("independent logarithm mean = %.12f, want about 1.5797000365", mean)
	}
	// Print the scaled residual to compare beyond the standard PRINT precision.
	traced := strings.Replace(string(source), "70 PRINT S", "70 PRINT (S-1.5797)*1E10", 1)
	var output strings.Builder
	if err := parseForRun(t, traced).Run(&output); err != nil {
		t.Fatal(err)
	}
	_, printed, _ := strings.Cut(output.String(), "\n")
	residual, err := strconv.ParseFloat(strings.TrimSpace(printed), 64)
	if got := 1.5797 + residual/1e10; err != nil || math.Abs(got-mean) > 1e-12 {
		t.Errorf("BASIC mean = %.12f from %q, want %.12f", got, printed, mean)
	}
}
