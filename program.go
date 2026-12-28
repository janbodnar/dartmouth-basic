// Package basic parses and executes saved Dartmouth BASIC programs.
package basic

import "fmt"

// Position locates an instruction or token in the original file.
// Line and byte Column are one-based. Number is zero before a valid
// BASIC instruction number has been read.
type Position struct {
	Filename string
	Line     int
	Column   int
	Number   int
}

// SyntaxError reports a source validation failure.
type SyntaxError struct {
	Position Position
	Message  string
}

func (err *SyntaxError) Error() string {
	return fmt.Sprintf("%s: %s", err.Position, err.Message)
}

func (pos Position) String() string {
	location := fmt.Sprintf("%s:%d:%d", pos.Filename, pos.Line, pos.Column)
	if pos.Number != 0 {
		location += fmt.Sprintf(" (BASIC %d)", pos.Number)
	}
	return location
}

// Program holds validated instructions in increasing BASIC number order.
type Program struct {
	Lines       []Line
	flow        []lineFlow
	data        []float64
	definitions map[string]Def
	arrayBounds map[string][]int
}

type Line struct {
	Position  Position
	Statement Statement
}

type Statement interface {
	statement()
}

type Let struct {
	Target Variable
	Value  Expr
}

// Print holds comma-separated fields. A field can start with a quoted label,
// optionally followed by an expression. A blank PRINT has no fields.
type Print struct {
	Fields []PrintField
}

type PrintField struct {
	Label *string
	Value Expr
}

type End struct{}

type GoTo struct {
	Target int
}

type GoSub struct {
	Target int
}

type Return struct{}

type If struct {
	Left, Right Expr
	Relation    string
	Target      int
}

type For struct {
	Name               string
	Start, Limit, Step Expr // A nil Step uses the default increment of one.
}

type Next struct {
	Name string
}

type Read struct {
	Targets []Variable
}

type Data struct {
	Values []float64
}

type Def struct {
	Name, Parameter string
	Body            Expr
}

type Dim struct {
	Declarations []ArrayDeclaration
}

type ArrayDeclaration struct {
	Name   string
	Bounds []int
}

// Rem holds the original text after the REM keyword.
type Rem struct {
	Text string
}

func (Let) statement()    {}
func (Print) statement()  {}
func (End) statement()    {}
func (GoTo) statement()   {}
func (GoSub) statement()  {}
func (Return) statement() {}
func (If) statement()     {}
func (For) statement()    {}
func (Next) statement()   {}
func (Read) statement()   {}
func (Data) statement()   {}
func (Def) statement()    {}
func (Dim) statement()    {}
func (Rem) statement()    {}

type Expr interface {
	expression()
}

// Number retains decimal spelling for conversion during evaluation.
type Number struct {
	Literal string
}

type Variable struct {
	Name       string
	Subscripts []Expr
}

type Unary struct {
	Operator string
	Operand  Expr
}

type Binary struct {
	Operator    string
	Left, Right Expr
}

type Call struct {
	Name     string
	Argument Expr
}

func (Number) expression()   {}
func (Variable) expression() {}
func (Unary) expression()    {}
func (Binary) expression()   {}
func (Call) expression()     {}
