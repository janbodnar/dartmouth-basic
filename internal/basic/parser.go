package basic

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// Parse reads and validates a complete saved program. It returns no program
// on error. The filename is used in source locations and read diagnostics.
func Parse(filename string, source io.Reader) (*Program, error) {
	reader := bufio.NewReader(source)
	program := &Program{}
	var calls []functionReference
	var arrays []arrayReference
	seen := make(map[int]Position)
	for physical := 1; ; physical++ {
		line, readErr := reader.ReadString('\n')
		if readErr != nil && readErr != io.EOF {
			return nil, fmt.Errorf("%s: reading source: %w", filename, readErr)
		}
		if strings.HasSuffix(line, "\n") {
			line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		}
		lx := lexer{line: line}
		start := lx.skipSpace(0)
		if start < len(line) {
			pos := Position{Filename: filename, Line: physical, Column: start + 1}
			number, end, err := parseInstructionNumber(&lx, pos)
			if err != nil {
				return nil, err
			}
			pos.Number = number
			if previous, exists := seen[pos.Number]; exists {
				return nil, &SyntaxError{pos, fmt.Sprintf("duplicate instruction number (first used on physical line %d)", previous.Line)}
			}
			lx.next = end
			parser := lineParser{lexer: lx, position: pos}
			statement, err := parser.parseStatement()
			if err != nil {
				return nil, err
			}
			calls = append(calls, parser.calls...)
			arrays = append(arrays, parser.arrays...)
			seen[pos.Number] = pos
			program.Lines = append(program.Lines, Line{Position: pos, Statement: statement})
		}
		if readErr == io.EOF {
			break
		}
	}
	if len(program.Lines) == 0 {
		return nil, &SyntaxError{Position{Filename: filename, Line: 1, Column: 1}, "program requires a final END"}
	}
	sort.Slice(program.Lines, func(i, j int) bool {
		return program.Lines[i].Position.Number < program.Lines[j].Position.Number
	})
	last := len(program.Lines) - 1
	for _, line := range program.Lines[:last] {
		if _, ok := line.Statement.(End); ok {
			return nil, &SyntaxError{line.Position, "END must be the last instruction in BASIC number order"}
		}
	}
	if _, ok := program.Lines[last].Statement.(End); !ok {
		return nil, &SyntaxError{program.Lines[last].Position, "last instruction must be END"}
	}
	if err := program.resolveControlFlow(); err != nil {
		return nil, err
	}
	if err := program.collectData(); err != nil {
		return nil, err
	}
	if err := program.resolveFunctions(calls); err != nil {
		return nil, err
	}
	if err := program.resolveArrays(arrays); err != nil {
		return nil, err
	}
	return program, nil
}

func parseInstructionNumber(lx *lexer, pos Position) (number, end int, err error) {
	start := pos.Column - 1
	end = lx.skipDigits(start)
	if end == start {
		return 0, end, &SyntaxError{pos, "expected a BASIC instruction number"}
	}
	digits := lx.line[start:end]
	if len(digits) <= 5 {
		number, _ = strconv.Atoi(digits)
	}
	if number == 0 {
		return 0, end, &SyntaxError{pos, fmt.Sprintf("BASIC instruction number %q must be 1 through 99999 in at most five digits", digits)}
	}
	return number, end, nil
}

type lineParser struct {
	lexer    lexer
	position Position
	current  token
	calls    []functionReference
	arrays   []arrayReference
}

func (p *lineParser) advance() {
	p.current = p.lexer.scan()
}

func (p *lineParser) fail(message string) error {
	pos := p.position
	pos.Column = p.current.column
	if p.current.kind == invalid {
		message = p.current.text
	}
	return &SyntaxError{pos, message}
}

func (p *lineParser) parseStatement() (Statement, error) {
	p.advance()
	var statement Statement
	var err error
	switch p.current.kind {
	case letKeyword:
		p.advance()
		statement, err = p.parseLet()
	case printKeyword:
		p.advance()
		statement, err = p.parsePrint()
	case endKeyword:
		p.advance()
		statement = End{}
	case gotoKeyword, goKeyword:
		statement, err = p.parseGoTo()
	case gosubKeyword:
		p.advance()
		var target int
		target, err = p.parseTarget()
		statement = GoSub{Target: target}
	case returnKeyword:
		p.advance()
		statement = Return{}
	case ifKeyword:
		p.advance()
		statement, err = p.parseIf()
	case forKeyword:
		p.advance()
		statement, err = p.parseFor()
	case nextKeyword:
		p.advance()
		var name string
		name, err = p.parseCounter()
		statement = Next{Name: name}
	case readKeyword:
		p.advance()
		statement, err = p.parseRead()
	case dataKeyword:
		p.advance()
		statement, err = p.parseData()
	case defKeyword:
		p.advance()
		statement, err = p.parseDef()
	case dimKeyword:
		p.advance()
		statement, err = p.parseDim()
	case remKeyword:
		// The rest of the line is remark text, even if it looks like BASIC.
		return Rem{Text: p.lexer.line[p.lexer.next:]}, nil
	case eol:
		return nil, p.fail("expected a statement after instruction number")
	default:
		return nil, p.fail(fmt.Sprintf("unknown statement %q", p.current.text))
	}
	if err != nil {
		return nil, err
	}
	if p.current.kind != eol {
		return nil, p.fail(fmt.Sprintf("unexpected %q after statement", p.current.text))
	}
	return statement, nil
}

func (p *lineParser) parseName() (string, error) {
	name := p.current.text
	if p.current.kind != identifier || (len(name) != 1 && (len(name) != 2 || !isDigit(name[1]))) {
		return "", p.fail(fmt.Sprintf("invalid scalar name %q (expected a letter with an optional digit)", name))
	}
	p.advance()
	return name, nil
}

func (p *lineParser) parseLet() (Statement, error) {
	target, err := p.parseVariable()
	if err != nil {
		return nil, err
	}
	if p.current.kind != equal {
		return nil, p.fail("expected '=' after LET variable")
	}
	p.advance()
	value, err := p.parseExpr(addPrecedence)
	if err != nil {
		return nil, err
	}
	return Let{Target: target, Value: value}, nil
}

func (p *lineParser) parsePrint() (Statement, error) {
	var statement Print
	if p.current.kind == eol {
		return statement, nil
	}
	for {
		var field PrintField
		if p.current.kind == label {
			text := p.current.text
			field.Label = &text
			p.advance()
		}
		if field.Label == nil || (p.current.kind != comma && p.current.kind != eol) {
			value, err := p.parseExpr(addPrecedence)
			if err != nil {
				return nil, err
			}
			field.Value = value
		}
		statement.Fields = append(statement.Fields, field)
		if p.current.kind != comma {
			return statement, nil
		}
		p.advance()
	}
}

const (
	addPrecedence = iota + 1
	multiplyPrecedence
	signPrecedence
	powerPrecedence
)

func precedence(kind tokenKind) int {
	switch kind {
	case plus, minus:
		return addPrecedence
	case times, divide:
		return multiplyPrecedence
	case power:
		return powerPrecedence
	default:
		return 0
	}
}

func (p *lineParser) parseExpr(minimum int) (Expr, error) {
	left, err := p.parseOperand()
	if err != nil {
		return nil, err
	}
	for binding := precedence(p.current.kind); binding >= minimum; binding = precedence(p.current.kind) {
		operator := p.current
		p.advance()
		rightMinimum := binding + 1
		if operator.kind == power {
			rightMinimum = binding // Powers associate to the right.
		}
		right, err := p.parseExpr(rightMinimum)
		if err != nil {
			return nil, err
		}
		left = Binary{Operator: operator.text, Left: left, Right: right}
	}
	return left, nil
}

func (p *lineParser) parseOperand() (Expr, error) {
	current := p.current
	switch current.kind {
	case number:
		p.advance()
		return Number{Literal: current.text}, nil
	case identifier:
		if isUserFunction(current.text) || mathFunctions[current.text] != nil || current.text == "RND" {
			return p.parseCall()
		}
		variable, err := p.parseVariable()
		if err != nil {
			return nil, err
		}
		return variable, nil
	case plus, minus:
		p.advance()
		expr, err := p.parseExpr(signPrecedence)
		if err != nil {
			return nil, err
		}
		return Unary{Operator: current.text, Operand: expr}, nil
	case leftParen:
		p.advance()
		expr, err := p.parseExpr(addPrecedence)
		if err != nil {
			return nil, err
		}
		if p.current.kind != rightParen {
			return nil, p.fail("expected ')' after grouped formula")
		}
		p.advance()
		return expr, nil
	default:
		return nil, p.fail("expected a formula operand")
	}
}
