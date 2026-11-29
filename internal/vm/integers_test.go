package vm_test

import (
	"bytes"
	"strings"
	"testing"

	"gopy/internal/compiler"
	"gopy/internal/parser"
	"gopy/internal/vm"
)

func TestIntegerExecution(t *testing.T) {
	tests := []struct {
		name, source, output, failure string
	}{
		{
			name:   "literal and arithmetic beyond int64",
			source: "print(9223372036854775807 + 1, -9223372036854775808 - 1)\nprint(100000000000000000000 * 100000000000000000000)",
			output: "9223372036854775808 -9223372036854775809\n10000000000000000000000000000000000000000\n",
		},
		{
			name:   "decimal underscores",
			source: "print(100_000_000_000_000_000_000, 00_0)",
			output: "100000000000000000000 0\n",
		},
		{
			name:   "floor division with each sign combination",
			source: "print(17 // 5, 17 % 5)\nprint(-17 // 5, -17 % 5)\nprint(17 // -5, 17 % -5)\nprint(-17 // -5, -17 % -5)",
			output: "3 2\n-4 3\n-4 -3\n3 -2\n",
		},
		{
			name:   "exact division and zero",
			source: "print(-20 // 5, -20 % 5, 20 // -5, 20 % -5, 0 // -5, 0 % -5)",
			output: "-4 0 -4 0 0 0\n",
		},
		{
			name: "large quotient and remainder",
			source: "a = -100000000000000000001\nb = 10\n" +
				"print(a // b, a % b)\nprint(a == (a // b) * b + a % b)",
			output: "-10000000000000000001 9\nTrue\n",
		},
		{
			name:   "comparison",
			source: "a = 100000000000000000000\nprint(a == a, a != a + 1, a < a + 1, a <= a, a > a - 1, a >= a)",
			output: "True True True True True True\n",
		},
		{
			name: "integer conditions",
			source: "if 100000000000000000000:\n    print(1)\n" +
				"if 100000000000000000000 - 100000000000000000000:\n    print(2)\nelse:\n    print(0)\n",
			output: "1\n0\n",
		},
		{
			name: "immutable variables and constants across calls",
			source: "def change(n):\n    other = n\n    n = -n + 1\n    print(other)\n    return +n\n" +
				"def constant():\n    return -100000000000000000000\n" +
				"a = 100000000000000000000\nprint(change(a), a)\nprint(constant(), constant())",
			output: "100000000000000000000\n-99999999999999999999 100000000000000000000\n" +
				"-100000000000000000000 -100000000000000000000\n",
		},
		{
			name: "recursive factorial",
			source: "def factorial(n):\n    if n < 2:\n        return 1\n" +
				"    return n * factorial(n - 1)\nprint(factorial(25))",
			output: "15511210043330985984000000\n",
		},
		{name: "division by zero", source: "print(100000000000000000000 // 0)", failure: "division by zero"},
		{name: "modulo by zero", source: "print(1 % 0)", failure: "division by zero"},
		{name: "float remains unsupported", source: "print(1.5)", failure: "unsupported integer literal"},
		{name: "repeated underscores", source: "print(1__0)", failure: "unsupported integer literal"},
		{name: "trailing underscore", source: "print(10_)", failure: "unsupported integer literal"},
		{name: "leading zero", source: "print(0123)", failure: "leading zeros"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree, err := parser.Parse(tt.source)
			if err != nil {
				t.Fatal(err)
			}
			code, err := compiler.Compile(tree)
			var output bytes.Buffer
			if err == nil {
				err = vm.Run(code, &output)
			}
			if tt.failure != "" {
				if err == nil || !strings.Contains(err.Error(), tt.failure) {
					t.Fatalf("expected %q, got %v", tt.failure, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if output.String() != tt.output {
				t.Fatalf("output %q, want %q", output.String(), tt.output)
			}
		})
	}
}
