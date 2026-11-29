package runtime

import (
	"fmt"
	"math/big"
	"strings"
)

// Integer holds an arbitrary-precision integer. Operations allocate new values
// so assignments, function arguments, and bytecode constants can safely share it.
type Integer struct {
	value *big.Int
}

// ParseInteger reads an unsigned decimal literal. Signs are unary operators.
func ParseInteger(source string) (Integer, error) {
	for i, char := range source {
		if char >= '0' && char <= '9' {
			continue
		}
		if char == '_' && i > 0 && i+1 < len(source) &&
			source[i-1] >= '0' && source[i-1] <= '9' &&
			source[i+1] >= '0' && source[i+1] <= '9' {
			continue
		}
		return Integer{}, fmt.Errorf("unsupported integer literal %q", source)
	}
	digits := strings.ReplaceAll(source, "_", "")
	if len(digits) > 1 && digits[0] == '0' && strings.TrimLeft(digits, "0") != "" {
		return Integer{}, fmt.Errorf("leading zeros in decimal integer literal %q", source)
	}
	value, ok := new(big.Int).SetString(digits, 10)
	if !ok {
		return Integer{}, fmt.Errorf("unsupported integer literal %q", source)
	}
	return Integer{value: value}, nil
}

func (n Integer) String() string {
	return n.value.String()
}

func Unary(op string, operand any) (any, error) {
	n, ok := operand.(Integer)
	if !ok {
		return nil, fmt.Errorf("unary %s requires an integer", op)
	}
	switch op {
	case "+":
		return n, nil
	case "-":
		return Integer{value: new(big.Int).Neg(n.value)}, nil
	default:
		return nil, fmt.Errorf("unsupported unary operator %q", op)
	}
}
