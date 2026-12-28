package basic

import (
	"fmt"
	"math"
	"slices"
	"strconv"
)

const (
	defaultArrayBound = 10
	maxArrayElements  = 1500
)

type arrayReference struct {
	name     string
	rank     int
	position Position
}

func (p *lineParser) parseVariable() (Variable, error) {
	pos := p.position
	pos.Column = p.current.column
	name, err := p.parseName()
	variable := Variable{Name: name}
	if err != nil || p.current.kind != leftParen {
		return variable, err
	}
	if len(name) != 1 {
		return Variable{}, &SyntaxError{pos, "array name must be a single letter"}
	}
	p.advance()
	for {
		expr, err := p.parseExpr(addPrecedence)
		if err != nil {
			return Variable{}, err
		}
		variable.Subscripts = append(variable.Subscripts, expr)
		if p.current.kind != comma {
			break
		}
		if len(variable.Subscripts) == 2 {
			return Variable{}, p.fail("array requires one or two subscripts")
		}
		p.advance()
	}
	if p.current.kind != rightParen {
		return Variable{}, p.fail("expected ')' after array subscripts")
	}
	p.advance()
	p.arrays = append(p.arrays, arrayReference{name, len(variable.Subscripts), pos})
	return variable, nil
}

func (p *lineParser) parseDim() (Statement, error) {
	var statement Dim
	for {
		declaration, err := p.parseArrayDeclaration()
		if err != nil {
			return nil, err
		}
		statement.Declarations = append(statement.Declarations, declaration)
		if p.current.kind != comma {
			return statement, nil
		}
		p.advance()
	}
}

func (p *lineParser) parseArrayDeclaration() (ArrayDeclaration, error) {
	if p.current.kind != identifier || len(p.current.text) != 1 {
		return ArrayDeclaration{}, p.fail("DIM requires a single-letter array name")
	}
	declaration := ArrayDeclaration{Name: p.current.text}
	p.advance()
	if p.current.kind != leftParen {
		return ArrayDeclaration{}, p.fail("expected '(' after DIM array name")
	}
	p.advance()
	for {
		bound, err := strconv.Atoi(p.current.text)
		if p.current.kind != number || err != nil || bound < 0 {
			return ArrayDeclaration{}, p.fail("DIM bound must be a nonnegative integer literal")
		}
		if bound >= maxArrayElements {
			return ArrayDeclaration{}, p.fail(fmt.Sprintf("array storage exceeds %d elements", maxArrayElements))
		}
		declaration.Bounds = append(declaration.Bounds, bound)
		p.advance()
		if p.current.kind != comma {
			break
		}
		if len(declaration.Bounds) == 2 {
			return ArrayDeclaration{}, p.fail("DIM requires one or two bounds")
		}
		p.advance()
	}
	if p.current.kind != rightParen {
		return ArrayDeclaration{}, p.fail("expected ')' after DIM bounds")
	}
	p.advance()
	return declaration, nil
}

func (program *Program) resolveArrays(references []arrayReference) error {
	program.arrayBounds = make(map[string][]int)
	remaining := maxArrayElements
	for _, line := range program.Lines {
		dim, ok := line.Statement.(Dim)
		if !ok {
			continue
		}
		for _, declaration := range dim.Declarations {
			if _, exists := program.arrayBounds[declaration.Name]; exists {
				return &SyntaxError{line.Position, fmt.Sprintf("duplicate DIM for array %s", declaration.Name)}
			}
			remaining -= arraySize(declaration.Bounds)
			if remaining < 0 {
				return &SyntaxError{line.Position, fmt.Sprintf("array storage exceeds %d elements", maxArrayElements)}
			}
			program.arrayBounds[declaration.Name] = slices.Clone(declaration.Bounds)
		}
	}
	for _, ref := range references {
		bounds, exists := program.arrayBounds[ref.name]
		if exists {
			if len(bounds) != ref.rank {
				return &SyntaxError{ref.position, fmt.Sprintf("array %s requires %d subscripts, got %d", ref.name, len(bounds), ref.rank)}
			}
			continue
		}
		bounds = make([]int, ref.rank)
		for i := range bounds {
			bounds[i] = defaultArrayBound
		}
		remaining -= arraySize(bounds)
		if remaining < 0 {
			return &SyntaxError{ref.position, fmt.Sprintf("array storage exceeds %d elements", maxArrayElements)}
		}
		program.arrayBounds[ref.name] = bounds
	}
	return nil
}

func arraySize(bounds []int) int {
	size := 1
	for _, bound := range bounds {
		size *= bound + 1
	}
	return size
}

type arrayStorage struct {
	bounds []int
	values []float64
}

func (program *Program) newArrays() map[string]arrayStorage {
	arrays := make(map[string]arrayStorage, len(program.arrayBounds))
	for name, bounds := range program.arrayBounds {
		arrays[name] = arrayStorage{bounds: bounds, values: make([]float64, arraySize(bounds))}
	}
	return arrays
}

func (state evaluator) arrayElement(variable Variable) (*float64, error) {
	array := state.arrays[variable.Name]
	if len(array.bounds) != len(variable.Subscripts) {
		return nil, fmt.Errorf("invalid array reference to %s", variable.Name)
	}
	offset := 0
	for i, expr := range variable.Subscripts {
		index, err := state.evaluate(expr)
		if err != nil {
			return nil, err
		}
		bound := array.bounds[i]
		if index < 0 || index > float64(bound) || index != math.Trunc(index) {
			return nil, fmt.Errorf("array %s subscript %d (%g) must be an integer in 0 through %d", variable.Name, i+1, index, bound)
		}
		offset = offset*(bound+1) + int(index)
	}
	return &array.values[offset], nil
}

func (state evaluator) assign(target Variable, value float64) error {
	if len(target.Subscripts) == 0 {
		state.variables[target.Name] = value
		return nil
	}
	element, err := state.arrayElement(target)
	if err != nil {
		return err
	}
	*element = value
	return nil
}
