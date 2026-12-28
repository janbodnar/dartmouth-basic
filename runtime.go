package basic

import (
	"fmt"
	"io"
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

// Run executes a parsed program with a fresh set of scalar variables.
func (program *Program) Run(output io.Writer) error {
	variables := make(map[string]float64)
	for _, line := range program.Lines {
		switch statement := line.Statement.(type) {
		case Let:
			value, err := evaluate(statement.Value, variables)
			if err != nil {
				return &RuntimeError{line.Position, err}
			}
			variables[statement.Name] = value
		case Print:
			if err := executePrint(statement, variables, output); err != nil {
				return &RuntimeError{line.Position, err}
			}
		case End:
			return nil
		default:
			return &RuntimeError{line.Position, fmt.Errorf("unsupported statement %T", statement)}
		}
	}
	return fmt.Errorf("program ended without END")
}

func executePrint(statement Print, variables map[string]float64, output io.Writer) error {
	var layout printLayout
	for i, field := range statement.Fields {
		start := layout.position
		zones := 1
		if field.Label != nil {
			layout.writeLabel(*field.Label)
		}
		if field.Value != nil {
			value, err := evaluate(field.Value, variables)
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
