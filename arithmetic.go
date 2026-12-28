package basic

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func evaluate(expr Expr, variables map[string]float64) (float64, error) {
	switch expr := expr.(type) {
	case Number:
		value, err := strconv.ParseFloat(expr.Literal, 64)
		if err != nil {
			return 0, fmt.Errorf("numeric literal %s: %w", expr.Literal, err)
		}
		significand, _, _ := strings.Cut(expr.Literal, "E")
		if value == 0 && strings.Trim(significand, "0.") != "" {
			return 0, fmt.Errorf("numeric literal %s underflows to zero", expr.Literal)
		}
		return value, nil
	case Variable:
		return variables[expr.Name], nil
	case Unary:
		value, err := evaluate(expr.Operand, variables)
		if expr.Operator == "-" {
			value = -value
		}
		return value, err
	case Binary:
		left, err := evaluate(expr.Left, variables)
		if err != nil {
			return 0, err
		}
		right, err := evaluate(expr.Right, variables)
		if err != nil {
			return 0, err
		}
		return calculate(expr.Operator, left, right)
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
