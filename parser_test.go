package basic

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestParseRemarkPreservesText(t *testing.T) {
	const text = "\tDo not parse \" this: GO TO 700; café  "
	program, err := Parse("remark.bas", strings.NewReader("20 END\r\n10 rEm"+text+"\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := program.Lines[0].Statement; got != (Rem{Text: text}) {
		t.Errorf("statement = %#v, want REM with text %q", got, text)
	}
}

func TestParseSortedProgram(t *testing.T) {
	source := "\r\n\t99999 eNd\r\n00001\tlet x0 = (7 + 8)/3\r\n \t\r\n 20 print \" MiXeD ↑ \"x0, .5 e - 2, \"\""
	program, err := Parse("order.bas", strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	label := " MiXeD ↑ "
	empty := ""
	want := []Line{
		{
			Position: Position{"order.bas", 3, 1, 1},
			Statement: Let{Variable{Name: "X0"}, Binary{"/",
				Binary{"+", Number{"7"}, Number{"8"}},
				Number{"3"},
			}},
		},
		{
			Position: Position{"order.bas", 5, 2, 20},
			Statement: Print{Fields: []PrintField{
				{Label: &label, Value: Variable{Name: "X0"}},
				{Value: Number{".5E-2"}},
				{Label: &empty},
			}},
		},
		{Position: Position{"order.bas", 2, 2, 99999}, Statement: End{}},
	}
	if !reflect.DeepEqual(program.Lines, want) {
		t.Errorf("lines = %#v, want %#v", program.Lines, want)
	}
}

func TestParseFormulaPrecedence(t *testing.T) {
	source := "10 LET A = -2↑3^2 + 5.E3 * +N5 - 4/2/2\n20 PRINT\n30 END\n"
	program, err := Parse("formula.bas", strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	want := Let{Variable{Name: "A"}, Binary{"-",
		Binary{"+",
			Unary{"-", Binary{"^", Number{"2"}, Binary{"^", Number{"3"}, Number{"2"}}}},
			Binary{"*", Number{"5.E3"}, Unary{"+", Variable{Name: "N5"}}},
		},
		Binary{"/", Binary{"/", Number{"4"}, Number{"2"}}, Number{"2"}},
	}}
	if got := program.Lines[0].Statement; !reflect.DeepEqual(got, want) {
		t.Errorf("statement = %#v, want %#v", got, want)
	}
	if print, ok := program.Lines[1].Statement.(Print); !ok || len(print.Fields) != 0 {
		t.Errorf("blank PRINT = %#v", program.Lines[1].Statement)
	}
}

func TestParseSyntaxErrors(t *testing.T) {
	for _, test := range []struct {
		name, source, message string
		line, column, number  int
	}{
		{"missing number", "\n\tPRINT 1", "expected a BASIC instruction number", 2, 2, 0},
		{"zero number", "0 END", "1 through 99999", 1, 1, 0},
		{"large number", " 100000 END", "1 through 99999", 1, 2, 0},
		{"wide number field", "000001 END", "at most five digits", 1, 1, 0},
		{"duplicate number", "7 PRINT 1\n\n 00007 END", "first used on physical line 1", 3, 2, 7},
		{"missing statement", "10 ", "expected a statement", 1, 4, 10},
		{"keyword boundary", "10 PRINTX\n20 END", "unknown statement", 1, 4, 10},
		{"long variable", "10 LET AX=3\n20 END", "invalid scalar name", 1, 8, 10},
		{"long variable suffix", "10 PRINT A11\n20 END", "invalid scalar name", 1, 10, 10},
		{"string variable", "10 LET A$=1\n20 END", "unexpected character", 1, 9, 10},
		{"missing assignment", "10 LET A 1\n20 END", "expected '='", 1, 10, 10},
		{"missing operand", "10 PRINT 1+\n20 END", "expected a formula operand", 1, 12, 10},
		{"missing close parenthesis", "10 PRINT (1+2\n20 END", "expected ')'", 1, 14, 10},
		{"malformed decimal", "10 PRINT .\n20 END", "expected a digit", 1, 10, 10},
		{"malformed exponent", "10 PRINT 5 E +\n20 END", "expected exponent digits", 1, 10, 10},
		{"long significand", "10 PRINT .1234567890\n20 END", "more than 9 significand digits", 1, 10, 10},
		{"unterminated label", "10 PRINT \"text\n20 END", "unterminated quoted label", 1, 10, 10},
		{"invalid encoding", "10 PRINT \"\xff\"\n20 END", "not valid UTF-8", 1, 10, 10},
		{"missing print field", "10 PRINT 1,,2\n20 END", "expected a formula operand", 1, 12, 10},
		{"missing print comma", "10 PRINT 1 2\n20 END", "unexpected", 1, 12, 10},
		{"end operand", "10 END 1", "after statement", 1, 8, 10},
		{"misplaced end", "30 PRINT 1\n\n 20 END", "END must be the last instruction", 3, 2, 20},
		{"multiple ends", "10 END\n20 END", "END must be the last instruction", 1, 1, 10},
		{"missing end", "20 PRINT 2\n10 PRINT 1", "last instruction must be END", 1, 1, 20},
		{"empty program", " \n\t", "requires a final END", 1, 1, 0},
		{"later malformed formula", "30 END\n10 PRINT 1\n20 LET A = *2", "expected a formula operand", 3, 12, 20},
	} {
		t.Run(test.name, func(t *testing.T) {
			program, err := Parse("input.bas", strings.NewReader(test.source))
			var syntax *SyntaxError
			if program != nil || !errors.As(err, &syntax) {
				t.Fatalf("Parse = (%v, %v), want a syntax error and no program", program, err)
			}
			want := Position{"input.bas", test.line, test.column, test.number}
			if syntax.Position != want || !strings.Contains(syntax.Message, test.message) {
				t.Errorf("error = %v at %+v, want %q at %+v", err, syntax.Position, test.message, want)
			}
		})
	}
}

func TestParseLongSourceLine(t *testing.T) {
	// Saved files do not impose a Teletype record width on source lines.
	label := strings.Repeat("x", 70_000)
	source := "10 PRINT \"" + label + "\"\n20 PRINT .123456789\n30 END"
	program, err := Parse("long.bas", strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	field := program.Lines[0].Statement.(Print).Fields[0]
	if field.Label == nil || *field.Label != label {
		t.Error("long label was not preserved")
	}
}
