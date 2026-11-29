package parser

import (
	"strings"
	"testing"
)

func TestInvalidWhileSyntax(t *testing.T) {
	tests := []struct {
		name, source, failure string
	}{
		{"missing colon", "while True\n    print(1)\n", "1:11: expected :"},
		{"missing indentation", "while True:\nprint(1)\n", "2:1: expected INDENT"},
		{"missing condition", "while:\n    print(1)\n", "1:6: expected expression"},
		{"break outside loop", "break\n", "1:1: break outside loop"},
		{"continue outside loop", "continue\n", "1:1: continue outside loop"},
		{"break in loop else", "while False:\n    print(0)\nelse:\n    break\n", "4:5: break outside loop"},
		{"function cannot break enclosing loop", "while False:\n    def f():\n        break\n", "3:9: break outside loop"},
		{"function cannot continue enclosing loop", "while False:\n    def f():\n        continue\n", "3:9: continue outside loop"},
		{"reserved parameter", "def f(while):\n    return 1\n", "expected a name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.source)
			if err == nil || !strings.Contains(err.Error(), tt.failure) {
				t.Fatalf("expected %q, got %v", tt.failure, err)
			}
		})
	}
}
