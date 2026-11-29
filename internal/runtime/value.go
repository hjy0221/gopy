// Package runtime implements operations on Python values.
package runtime

import "fmt"

// Truth reports whether a supported Python value is true in a condition.
func Truth(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case bool:
		return v
	case int64:
		return v != 0
	case string:
		return v != ""
	default:
		return true
	}
}

func Binary(op string, left, right any) (any, error) {
	if a, ok := left.(string); ok {
		if b, ok := right.(string); ok {
			switch op {
			case "+":
				return a + b, nil
			case "==":
				return a == b, nil
			case "!=":
				return a != b, nil
			case "<":
				return a < b, nil
			case "<=":
				return a <= b, nil
			case ">":
				return a > b, nil
			case ">=":
				return a >= b, nil
			}
		}
		return nil, fmt.Errorf("unsupported operands for %s", op)
	}
	a, aOK := left.(int64)
	b, bOK := right.(int64)
	if !aOK || !bOK {
		return nil, fmt.Errorf("%s requires integer operands", op)
	}
	switch op {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "==":
		return a == b, nil
	case "!=":
		return a != b, nil
	case "<":
		return a < b, nil
	case "<=":
		return a <= b, nil
	case ">":
		return a > b, nil
	case ">=":
		return a >= b, nil
	case "//", "%":
		if b == 0 {
			return nil, fmt.Errorf("division by zero")
		}
		q, r := a/b, a%b
		if r != 0 && (r < 0) != (b < 0) {
			q--
			r += b
		}
		if op == "%" {
			return r, nil
		}
		return q, nil
	default:
		return nil, fmt.Errorf("unsupported operator %q", op)
	}
}
