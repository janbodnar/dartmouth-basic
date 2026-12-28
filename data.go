package basic

import "fmt"

const maxDataValues = 200

func (p *lineParser) parseRead() (Statement, error) {
	var statement Read
	for {
		name, err := p.parseName()
		if err != nil {
			return nil, err
		}
		statement.Names = append(statement.Names, name)
		if p.current.kind != comma {
			return statement, nil
		}
		p.advance()
	}
}

func (p *lineParser) parseData() (Statement, error) {
	var statement Data
	for {
		negative := p.current.kind == minus
		if negative || p.current.kind == plus {
			p.advance()
		}
		if p.current.kind != number {
			return nil, p.fail("expected a numeric literal in DATA")
		}
		value, err := evaluate(Number{Literal: p.current.text}, nil)
		if err != nil {
			return nil, p.fail(err.Error())
		}
		if negative {
			value = -value
		}
		statement.Values = append(statement.Values, value)
		p.advance()
		if p.current.kind != comma {
			return statement, nil
		}
		p.advance()
	}
}

func (program *Program) collectData() error {
	for _, line := range program.Lines {
		statement, ok := line.Statement.(Data)
		if !ok {
			continue
		}
		if len(statement.Values) > maxDataValues-len(program.data) {
			return &SyntaxError{line.Position, fmt.Sprintf("program exceeds the limit of %d DATA values", maxDataValues)}
		}
		program.data = append(program.data, statement.Values...)
	}
	return nil
}
