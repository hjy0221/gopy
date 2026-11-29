package vm_test

import (
	"bytes"
	"strings"
	"testing"

	"gopy/internal/compiler"
	"gopy/internal/parser"
	"gopy/internal/vm"
)

func TestStringExecution(t *testing.T) {
	tests := []struct{ name, source, output, failure string }{
		{"unicode", "print('안녕' + '!')", "안녕!\n", ""},
		{"escapes", "print('a\\n\\t\\x41\\u0042\\U00000043\\101')", "a\n\tABCA\n", ""},
		{"quotes", "print('it\\'s', \"a\\\\b\")", "it's a\\b\n", ""},
		{"triple", "print('''first\nsecond''')", "first\nsecond\n", ""},
		{"truth", "if \"\":\n    print(0)\nelse:\n    print(1)\n", "1\n", ""},
		{"comparison", "print('a' < 'b', 'a' == 'a')", "True True\n", ""},
		{"type error", "print('a' + 1)", "", "unsupported operands"},
		{"bad escape", "print('\\x0')", "", "incomplete string escape"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree, err := parser.Parse(tt.source)
			var output bytes.Buffer
			if err == nil {
				code, compileErr := compiler.Compile(tree)
				err = compileErr
				if err == nil {
					err = vm.Run(code, &output)
				}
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
