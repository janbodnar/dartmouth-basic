package basic

import (
	"context"
	"fmt"
	"io"
	"math/rand/v2"
	"slices"
)

// RuntimeError reports the instruction at which execution or output failed.
type RuntimeError struct {
	Position Position
	Err      error
}

func (err *RuntimeError) Error() string {
	return fmt.Sprintf("%s: %v", err.Position, err.Err)
}

func (err *RuntimeError) Unwrap() error {
	return err.Err
}

// Run executes a parsed program with fresh execution state.
func (program *Program) Run(output io.Writer) error {
	return program.RunContext(context.Background(), output)
}

// RunContext executes with fresh state and checks for cancellation between
// instructions. Output already written is preserved.
func (program *Program) RunContext(ctx context.Context, output io.Writer) error {
	state := evaluator{
		variables:   make(map[string]float64),
		arrays:      program.newArrays(),
		definitions: program.definitions,
		random:      rand.New(rand.NewPCG(0, 0)),
	}
	variables := state.variables
	var loops []loopState
	var call subroutineCall
	dataCursor := 0
	for pc := 0; pc < len(program.Lines); {
		if err := ctx.Err(); err != nil {
			return err
		}
		line := program.Lines[pc]
		next := pc + 1
		target := -1
		switch statement := line.Statement.(type) {
		case Let:
			value, err := state.evaluate(statement.Value)
			if err != nil {
				return &RuntimeError{line.Position, err}
			}
			if err := state.assign(statement.Target, value); err != nil {
				return &RuntimeError{line.Position, err}
			}
		case Print:
			if err := executePrint(statement, state, output); err != nil {
				return &RuntimeError{line.Position, err}
			}
		case Read:
			remaining := len(program.data) - dataCursor
			// A new READ after consuming all DATA ends a data-driven program.
			if remaining == 0 {
				return nil
			}
			if remaining < len(statement.Targets) {
				return &RuntimeError{line.Position, fmt.Errorf("out of DATA: READ needs %d values, %d available", len(statement.Targets), remaining)}
			}
			for _, target := range statement.Targets {
				if err := state.assign(target, program.data[dataCursor]); err != nil {
					return &RuntimeError{line.Position, err}
				}
				dataCursor++
			}
		case Data, Def, Dim:
			// Declarations were processed before execution.
		case Rem:
			// A remark is a numbered instruction with no runtime effect.
		case GoTo:
			target = program.flow[pc].destination
		case GoSub:
			if call.resume != 0 {
				return &RuntimeError{line.Position, fmt.Errorf("nested GOSUB exceeds the limit of one active call")}
			}
			call = subroutineCall{resume: next, loops: slices.Clone(loops)}
			target = program.flow[pc].destination
		case Return:
			if call.resume == 0 {
				return &RuntimeError{line.Position, fmt.Errorf("RETURN without an active GOSUB")}
			}
			next, loops = call.resume, call.loops
			call = subroutineCall{}
		case If:
			taken, err := testCondition(statement, state)
			if err != nil {
				return &RuntimeError{line.Position, err}
			}
			if taken {
				target = program.flow[pc].destination
			}
		case For:
			start, loop, err := beginLoop(pc, statement, state)
			if err != nil {
				return &RuntimeError{line.Position, err}
			}
			if loop.includes(start) {
				variables[statement.Name] = start
				loops = append(loops, loop)
			} else {
				skipped, err := calculate("-", start, loop.step)
				if err != nil {
					return &RuntimeError{line.Position, err}
				}
				variables[statement.Name] = skipped
				next = program.flow[pc].destination + 1
			}
		case Next:
			loop := loops[len(loops)-1]
			current := variables[statement.Name]
			candidate := current + loop.step
			if current != loop.limit && loop.includes(candidate) {
				if candidate == current {
					return &RuntimeError{line.Position, fmt.Errorf("STEP does not advance counter %s at float64 precision", statement.Name)}
				}
				variables[statement.Name] = candidate
				next = program.flow[pc].destination + 1
			} else {
				loops = loops[:len(loops)-1]
			}
		case End:
			return nil
		default:
			return &RuntimeError{line.Position, fmt.Errorf("unsupported statement %T", statement)}
		}
		if target >= 0 {
			// A branch or call can leave active loops but cannot enter the
			// body of a loop whose FOR has not run. Targeting a FOR restarts it.
			required := program.flow[target].enclosing
			for len(loops) > 0 && loops[len(loops)-1].opening != required {
				loops = loops[:len(loops)-1]
			}
			if required != noLoop && len(loops) == 0 {
				return &RuntimeError{line.Position, fmt.Errorf("branch to BASIC %d enters an inactive FOR loop", program.Lines[target].Position.Number)}
			}
			next = target
		}
		pc = next
	}
	return fmt.Errorf("program ended without END")
}

type subroutineCall struct {
	resume int // Index after GOSUB, or zero when there is no pending RETURN.
	loops  []loopState
}

func testCondition(statement If, state evaluator) (bool, error) {
	left, err := state.evaluate(statement.Left)
	if err != nil {
		return false, err
	}
	right, err := state.evaluate(statement.Right)
	if err != nil {
		return false, err
	}
	switch statement.Relation {
	case "=":
		return left == right, nil
	case "<":
		return left < right, nil
	case ">":
		return left > right, nil
	case "<=":
		return left <= right, nil
	case ">=":
		return left >= right, nil
	case "<>":
		return left != right, nil
	default:
		return false, fmt.Errorf("unsupported comparison %q", statement.Relation)
	}
}

type loopState struct {
	opening     int
	limit, step float64
}

func beginLoop(opening int, statement For, state evaluator) (float64, loopState, error) {
	loop := loopState{opening: opening, step: 1}
	start, err := state.evaluate(statement.Start)
	if err != nil {
		return 0, loop, err
	}
	loop.limit, err = state.evaluate(statement.Limit)
	if err != nil {
		return 0, loop, err
	}
	if statement.Step != nil {
		loop.step, err = state.evaluate(statement.Step)
		if err != nil {
			return 0, loop, err
		}
	}
	if loop.step == 0 {
		return 0, loop, fmt.Errorf("FOR STEP must be nonzero")
	}
	return start, loop, nil
}

func (loop loopState) includes(value float64) bool {
	if loop.step < 0 {
		return value >= loop.limit
	}
	return value <= loop.limit
}

func executePrint(statement Print, state evaluator, output io.Writer) error {
	var layout printLayout
	for i, field := range statement.Fields {
		start := layout.position
		zones := 1
		if field.Label != nil {
			layout.writeLabel(*field.Label)
		}
		if field.Value != nil {
			value, err := state.evaluate(field.Value)
			if err != nil {
				return err
			}
			layout.writeNumber(formatNumber(value))
			if field.Label != nil {
				zones = 2
			}
		}
		if i+1 < len(statement.Fields) {
			layout.nextField(start + zones*printZone)
		}
	}
	layout.text.WriteByte('\n')
	text := layout.text.String()
	n, err := io.WriteString(output, text)
	if err == nil && n != len(text) {
		err = io.ErrShortWrite
	}
	if err != nil {
		return fmt.Errorf("writing PRINT output: %w", err)
	}
	return nil
}
