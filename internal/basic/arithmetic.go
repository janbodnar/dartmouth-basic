package basic

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func parseNumber(literal string) (float64, error) {
	value, err := strconv.ParseFloat(literal, 64)
	if err != nil {
		return 0, fmt.Errorf("numeric literal %s: %w", literal, err)
	}
	significand, _, _ := strings.Cut(literal, "E")
	if value == 0 && strings.Trim(significand, "0.") != "" {
		return 0, fmt.Errorf("numeric literal %s underflows to zero", literal)
	}
	return value, nil
}

func (state evaluator) evaluate(expr Expr) (float64, error) {
	switch expr := expr.(type) {
	case Number:
		return parseNumber(expr.Literal)
	case Variable:
		if len(expr.Subscripts) != 0 {
			element, err := state.arrayElement(expr)
			if err != nil {
				return 0, err
			}
			return *element, nil
		}
		if state.parameter != "" && expr.Name == state.parameter {
			return state.argument, nil
		}
		return state.variables[expr.Name], nil
	case Unary:
		value, err := state.evaluate(expr.Operand)
		if expr.Operator == "-" {
			value = -value
		}
		return value, err
	case Binary:
		left, err := state.evaluate(expr.Left)
		if err != nil {
			return 0, err
		}
		right, err := state.evaluate(expr.Right)
		if err != nil {
			return 0, err
		}
		return calculate(expr.Operator, left, right)
	case Call:
		return state.call(expr)
	default:
		return 0, fmt.Errorf("unsupported expression %T", expr)
	}
}

func calculate(operator string, left, right float64) (float64, error) {
	var result float64
	switch operator {
	case "+":
		result = left + right
	case "-":
		result = left - right
	case "*":
		result = left * right
	case "/":
		if right == 0 {
			return 0, fmt.Errorf("division by zero")
		}
		result = left / right
	case "^":
		if left == 0 && right <= 0 {
			return 0, fmt.Errorf("zero raised to a nonpositive power")
		}
		result = math.Pow(math.Abs(left), right)
	default:
		return 0, fmt.Errorf("unsupported operator %q", operator)
	}
	if math.IsInf(result, 0) || math.IsNaN(result) {
		return 0, fmt.Errorf("arithmetic result for %q is out of range", operator)
	}
	if result == 0 && left != 0 && right != 0 && (operator == "*" || operator == "/" || operator == "^") {
		return 0, fmt.Errorf("arithmetic result for %q underflows to zero", operator)
	}
	return result, nil
}
