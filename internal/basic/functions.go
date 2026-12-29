package basic

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
)

var mathFunctions = map[string]func(float64) float64{
	"SIN": math.Sin,
	"COS": math.Cos,
	"TAN": math.Tan,
	"ATN": math.Atan,
	"EXP": math.Exp,
	"LOG": math.Log,
	"SQR": func(value float64) float64 { return math.Sqrt(math.Abs(value)) },
	"ABS": math.Abs,
	"INT": math.Trunc,
}

func isUserFunction(name string) bool {
	return len(name) == 3 && name[:2] == "FN" && isLetter(name[2])
}

type functionReference struct {
	name     string
	position Position
}

func (p *lineParser) parseCall() (Expr, error) {
	name := p.current.text
	pos := p.position
	pos.Column = p.current.column
	p.advance()
	if p.current.kind != leftParen {
		return nil, p.fail("expected '(' after function name")
	}
	p.advance()
	argument, err := p.parseExpr(addPrecedence)
	if err != nil {
		return nil, err
	}
	if p.current.kind != rightParen {
		return nil, p.fail("expected ')' after single function argument")
	}
	p.advance()
	if isUserFunction(name) {
		p.calls = append(p.calls, functionReference{name, pos})
	}
	return Call{Name: name, Argument: argument}, nil
}

func (p *lineParser) parseDef() (Statement, error) {
	name := p.current.text
	if p.current.kind != identifier || !isUserFunction(name) {
		return nil, p.fail("DEF requires a function name from FNA through FNZ")
	}
	p.advance()
	if p.current.kind != leftParen {
		return nil, p.fail("expected '(' after DEF function name")
	}
	p.advance()
	parameter, err := p.parseName()
	if err != nil {
		return nil, err
	}
	if p.current.kind != rightParen {
		return nil, p.fail("expected ')' after single DEF parameter")
	}
	p.advance()
	if p.current.kind != equal {
		return nil, p.fail("expected '=' after DEF parameter")
	}
	p.advance()
	body, err := p.parseExpr(addPrecedence)
	return Def{Name: name, Parameter: parameter, Body: body}, err
}

func (program *Program) resolveFunctions(calls []functionReference) error {
	program.definitions = make(map[string]Def)
	for _, line := range program.Lines {
		definition, ok := line.Statement.(Def)
		if !ok {
			continue
		}
		if _, exists := program.definitions[definition.Name]; exists {
			return &SyntaxError{line.Position, fmt.Sprintf("duplicate DEF for %s", definition.Name)}
		}
		program.definitions[definition.Name] = definition
	}
	for _, call := range calls {
		if _, exists := program.definitions[call.name]; !exists {
			return &SyntaxError{call.position, fmt.Sprintf("undefined function %s", call.name)}
		}
	}
	return nil
}

// Each DEF call gets a copy of the evaluator with its own parameter binding.
// The global variables, arrays, definition table and random stream are shared.
type evaluator struct {
	variables   map[string]float64
	arrays      map[string]arrayStorage
	definitions map[string]Def
	random      *rand.Rand
	parameter   string
	argument    float64
	active      []string
}

func (state evaluator) call(call Call) (float64, error) {
	if call.Name == "RND" {
		// The dummy argument is required by the syntax only.
		return state.random.Float64(), nil
	}
	argument, err := state.evaluate(call.Argument)
	if err != nil {
		return 0, err
	}
	if function := mathFunctions[call.Name]; function != nil {
		if call.Name == "LOG" && argument <= 0 {
			return 0, fmt.Errorf("LOG requires a positive argument")
		}
		result := function(argument)
		if math.IsInf(result, 0) || math.IsNaN(result) {
			return 0, fmt.Errorf("%s result is out of range", call.Name)
		}
		if call.Name == "EXP" && result == 0 {
			return 0, fmt.Errorf("EXP result underflows to zero")
		}
		return result, nil
	}
	definition, ok := state.definitions[call.Name]
	if !ok {
		return 0, fmt.Errorf("undefined function %s", call.Name)
	}
	if slices.Contains(state.active, call.Name) {
		return 0, fmt.Errorf("recursive call to %s", call.Name)
	}
	state.active = append(state.active, call.Name)
	state.parameter = definition.Parameter
	state.argument = argument
	result, err := state.evaluate(definition.Body)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", call.Name, err)
	}
	return result, nil
}
