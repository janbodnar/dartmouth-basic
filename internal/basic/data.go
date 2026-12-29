package basic

import "fmt"

const maxDataValues = 200

func (p *lineParser) parseRead() (Statement, error) {
	var statement Read
	for {
		target, err := p.parseVariable()
		if err != nil {
			return nil, err
		}
		statement.Targets = append(statement.Targets, target)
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
		value, err := parseNumber(p.current.text)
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
	if len(program.data) == 0 {
		for _, line := range program.Lines {
			if _, ok := line.Statement.(Read); ok {
				return &SyntaxError{line.Position, "READ requires DATA in the program"}
			}
		}
	}
	return nil
}
