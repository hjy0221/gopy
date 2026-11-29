// Package runtime implements operations on Python values.
package runtime

import (
	"fmt"
	"math/big"
)

// Truth reports whether a supported Python value is true in a condition.
func Truth(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case bool:
		return v
	case Integer:
		return v.value.Sign() != 0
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
	a, aOK := left.(Integer)
	b, bOK := right.(Integer)
	if !aOK || !bOK {
		return nil, fmt.Errorf("%s requires integer operands", op)
	}
	switch op {
	case "+":
		return Integer{value: new(big.Int).Add(a.value, b.value)}, nil
	case "-":
		return Integer{value: new(big.Int).Sub(a.value, b.value)}, nil
	case "*":
		return Integer{value: new(big.Int).Mul(a.value, b.value)}, nil
	case "==":
		return a.value.Cmp(b.value) == 0, nil
	case "!=":
		return a.value.Cmp(b.value) != 0, nil
	case "<":
		return a.value.Cmp(b.value) < 0, nil
	case "<=":
		return a.value.Cmp(b.value) <= 0, nil
	case ">":
		return a.value.Cmp(b.value) > 0, nil
	case ">=":
		return a.value.Cmp(b.value) >= 0, nil
	case "//", "%":
		if b.value.Sign() == 0 {
			return nil, fmt.Errorf("division by zero")
		}
		q, r := new(big.Int), new(big.Int)
		q.QuoRem(a.value, b.value, r)
		// Python rounds the quotient toward negative infinity. A nonzero
		// remainder has the divisor's sign, and a == q*b + r still holds.
		if r.Sign() != 0 && r.Sign() != b.value.Sign() {
			q.Sub(q, big.NewInt(1))
			r.Add(r, b.value)
		}
		if op == "%" {
			return Integer{value: r}, nil
		}
		return Integer{value: q}, nil
	default:
		return nil, fmt.Errorf("unsupported operator %q", op)
	}
}
