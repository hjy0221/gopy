package vm_test

import (
	"bytes"
	"testing"

	"gopy/internal/compiler"
	"gopy/internal/parser"
	"gopy/internal/vm"
)

func TestWhileExecution(t *testing.T) {
	tests := []struct {
		name, source, output string
	}{
		{
			name: "sum and final variable",
			source: `i = 1
total = 0
while i <= 5:
    total = total + i
    i = i + 1
print(total, i)`,
			output: "15 6\n",
		},
		{
			name: "condition is evaluated before every iteration",
			source: `def positive(n):
    print(n)
    return n > 0
n = 2
while positive(n):
    n = n - 1`,
			output: "2\n1\n0\n",
		},
		{
			name: "zero iterations still runs else",
			source: `while False:
    print("unexpected")
else:
    print("done")
print("after")`,
			output: "done\nafter\n",
		},
		{
			name: "nested loops with continue and break",
			source: `outer = 0
while outer < 2:
    outer = outer + 1
    inner = 0
    while inner < 3:
        inner = inner + 1
        if inner == 2:
            continue
        if inner == 3:
            break
        print(outer, inner)
    else:
        print("unexpected")
else:
    print("outer done")`,
			output: "1 1\n2 1\nouter done\n",
		},
		{
			name: "control in inner else belongs to outer loop",
			source: `i = 0
while i < 3:
    i = i + 1
    while False:
        print("unexpected")
    else:
        if i == 1:
            continue
        break
    print("unexpected")
else:
    print("unexpected")
print(i)`,
			output: "2\n",
		},
		{
			name: "return inside loop exits function",
			source: `def find(n):
    while n:
        if n == 2:
            return n
        n = n - 1
    return 0
print(find(3), find(0))`,
			output: "2 0\n",
		},
		{
			name: "strings and integers retain their truth values",
			source: `word = "hello"
while word:
    print(word)
    word = ""
n = 100000000000000000000
while n:
    print(n)
    n = n - 100000000000000000000
else:
    print(n)`,
			output: "hello\n100000000000000000000\n0\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree, err := parser.Parse(tt.source)
			if err != nil {
				t.Fatal(err)
			}
			code, err := compiler.Compile(tree)
			if err != nil {
				t.Fatal(err)
			}
			var output bytes.Buffer
			if err := vm.Run(code, &output); err != nil {
				t.Fatal(err)
			}
			if output.String() != tt.output {
				t.Fatalf("output %q, want %q", output.String(), tt.output)
			}
		})
	}
}
