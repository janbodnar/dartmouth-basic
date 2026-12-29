package basic

import (
	"fmt"
	"strconv"
)

func (p *lineParser) parseGoTo() (Statement, error) {
	separate := p.current.kind == goKeyword
	p.advance()
	if separate {
		if p.current.kind != toKeyword {
			return nil, p.fail("expected TO after GO")
		}
		p.advance()
	}
	target, err := p.parseTarget()
	return GoTo{Target: target}, err
}

func (p *lineParser) parseTarget() (int, error) {
	target, err := strconv.Atoi(p.current.text)
	if p.current.kind != number || err != nil || len(p.current.text) > 5 || target < 1 {
		return 0, p.fail("expected a destination instruction number from 1 through 99999")
	}
	p.advance()
	return target, nil
}

func (p *lineParser) parseIf() (Statement, error) {
	left, err := p.parseExpr(addPrecedence)
	if err != nil {
		return nil, err
	}
	if p.current.kind != equal && p.current.kind != relation {
		return nil, p.fail("expected a comparison operator in IF")
	}
	relation := p.current.text
	p.advance()
	right, err := p.parseExpr(addPrecedence)
	if err != nil {
		return nil, err
	}
	if p.current.kind != thenKeyword {
		return nil, p.fail("expected THEN after IF comparison")
	}
	p.advance()
	target, err := p.parseTarget()
	return If{Left: left, Right: right, Relation: relation, Target: target}, err
}

func (p *lineParser) parseCounter() (string, error) {
	if p.current.kind != identifier || len(p.current.text) != 1 {
		return "", p.fail("FOR and NEXT require a single-letter counter")
	}
	name := p.current.text
	p.advance()
	return name, nil
}

func (p *lineParser) parseFor() (Statement, error) {
	name, err := p.parseCounter()
	if err != nil {
		return nil, err
	}
	if p.current.kind != equal {
		return nil, p.fail("expected '=' after FOR counter")
	}
	p.advance()
	start, err := p.parseExpr(addPrecedence)
	if err != nil {
		return nil, err
	}
	if p.current.kind != toKeyword {
		return nil, p.fail("expected TO after FOR start")
	}
	p.advance()
	limit, err := p.parseExpr(addPrecedence)
	if err != nil {
		return nil, err
	}
	loop := For{Name: name, Start: start, Limit: limit}
	if p.current.kind == stepKeyword {
		p.advance()
		loop.Step, err = p.parseExpr(addPrecedence)
	}
	return loop, err
}

const noLoop = -1

type lineFlow struct {
	destination int // Branch or call target, or the other statement of a FOR/NEXT pair.
	enclosing   int // Innermost enclosing FOR, excluding the FOR line itself.
}

// resolveControlFlow runs after sorting, so targets and loop pairing use BASIC
// instruction order.
func (program *Program) resolveControlFlow() error {
	indices := make(map[int]int, len(program.Lines))
	for index, line := range program.Lines {
		indices[line.Position.Number] = index
	}

	program.flow = make([]lineFlow, len(program.Lines))
	enclosing := noLoop
	activeCounters := make(map[string]bool)
	for index, line := range program.Lines {
		flow := &program.flow[index]
		flow.enclosing = enclosing
		var target int
		switch statement := line.Statement.(type) {
		case GoTo:
			target = statement.Target
		case GoSub:
			target = statement.Target
		case If:
			target = statement.Target
		case For:
			if activeCounters[statement.Name] {
				return &SyntaxError{line.Position, fmt.Sprintf("FOR counter %s is already used by an enclosing loop", statement.Name)}
			}
			activeCounters[statement.Name] = true
			enclosing = index
		case Next:
			if enclosing == noLoop {
				return &SyntaxError{line.Position, fmt.Sprintf("NEXT %s without FOR", statement.Name)}
			}
			opening := program.Lines[enclosing]
			counter := opening.Statement.(For).Name
			if statement.Name != counter {
				return &SyntaxError{line.Position, fmt.Sprintf("NEXT %s does not match FOR %s at BASIC %d", statement.Name, counter, opening.Position.Number)}
			}
			delete(activeCounters, counter)
			flow.destination = enclosing
			program.flow[enclosing].destination = index
			enclosing = program.flow[enclosing].enclosing
		}
		if target != 0 {
			destination, ok := indices[target]
			if !ok {
				return &SyntaxError{line.Position, fmt.Sprintf("undefined destination BASIC %d", target)}
			}
			flow.destination = destination
		}
	}

	if enclosing != noLoop {
		opening := program.Lines[enclosing]
		return &SyntaxError{opening.Position, fmt.Sprintf("FOR %s without NEXT", opening.Statement.(For).Name)}
	}
	return nil
}
