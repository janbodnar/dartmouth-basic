package basic

import (
	"errors"
	"strings"
	"testing"
)

func TestReadOrderAndReset(t *testing.T) {
	checkControlOutput(t, `90 END
70 DATA +.5 e + 1, 4
10 READ A
20 IF A=1 THEN 40
30 READ A
40 READ B1,C
50 PRINT A*100+B1*10+C
60 GOTO 80
15 DATA 1,-2
80 READ D
85 PRINT D
`, " 85.\n 4.\n")
}

func TestDataLimit(t *testing.T) {
	first := "40 DATA " + strings.Repeat("1,", 99) + "1\n"
	second := "50 DATA " + strings.Repeat("1,", 99) + "2"
	body := `10 FOR I=1 TO 200
20 READ A
25 LET S=S+A
30 NEXT I
35 PRINT S
90 END
`
	checkControlOutput(t, second+"\n"+first+body, " 201.\n")

	program, err := Parse("limit.bas", strings.NewReader(second+",3\n"+first+body))
	var diagnostic *SyntaxError
	if program != nil || !errors.As(err, &diagnostic) || !strings.Contains(err.Error(), "200 DATA values") {
		t.Fatalf("Parse = (%v, %v), want a source error for 201 DATA values", program, err)
	}
	if diagnostic.Position.Line != 1 || diagnostic.Position.Number != 50 {
		t.Errorf("error at %+v, want physical line 1, BASIC 50", diagnostic.Position)
	}
}

func TestReadExhaustionLoop(t *testing.T) {
	checkControlOutput(t, `10 READ A,B
20 PRINT A*10+B
30 GO TO 10
40 DATA 1,2,3,4
50 END
`, " 12.\n 34.\n")
}

func TestReadWithoutData(t *testing.T) {
	const source = "10 PRINT 1\n20 GOTO 40\n30 READ A\n40 END"
	program, err := Parse("data.bas", strings.NewReader(source))
	var diagnostic *SyntaxError
	if program != nil || !errors.As(err, &diagnostic) || diagnostic.Position.Number != 30 ||
		diagnostic.Message != "READ requires DATA in the program" {
		t.Fatalf("Parse = (%v, %v), want a missing DATA source error at BASIC 30", program, err)
	}
}

func TestIncompleteRead(t *testing.T) {
	program := parseForRun(t, "5 READ A\n10 PRINT A\n20 READ A,B\n25 DATA 1,2\n30 END")
	for run := 1; run <= 2; run++ {
		var output strings.Builder
		err := program.Run(&output)
		var diagnostic *RuntimeError
		if !errors.As(err, &diagnostic) || diagnostic.Position.Number != 20 ||
			!strings.Contains(err.Error(), "READ needs 2 values, 1 available") {
			t.Fatalf("run %d: error = %v, want incomplete READ at BASIC 20", run, err)
		}
		if output.String() != " 1.\n" {
			t.Errorf("run %d: output = %q, want earlier PRINT only", run, output.String())
		}
	}
}

func TestReadDataSyntax(t *testing.T) {
	for _, statement := range []string{
		"READ", "READ A,", "READ A,,B", "READ 1", "READ LONG",
		"DATA", "DATA 1,", "DATA 1,,2", "DATA A", "DATA \"text\"",
		"DATA (1)", "DATA 1+2", "DATA --2", "DATA 1234567890", "DATA 1E309", "DATA 1E-400",
	} {
		t.Run(statement, func(t *testing.T) {
			program, err := Parse("data.bas", strings.NewReader("10 "+statement+"\n20 END"))
			var diagnostic *SyntaxError
			if program != nil || !errors.As(err, &diagnostic) || diagnostic.Position.Number != 10 {
				t.Fatalf("Parse = (%v, %v), want a source error at BASIC 10", program, err)
			}
		})
	}
}
