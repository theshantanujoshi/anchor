package regex

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestPreviewAuditUniversalClasses(t *testing.T) {
	for _, pattern := range []string{`[\d\D]`, `[\w\W]`, `[\s\S]`, `[^\d\D]`} {
		p, err := Compile(pattern, CompileOptions{})
		if err != nil {
			t.Fatalf("valid class %s: %v", pattern, err)
		}
		for _, input := range []string{"a", "界", "\n", "😀"} {
			got, err := p.Match(input)
			want := !strings.HasPrefix(pattern, "[^")
			if err != nil || got != want {
				t.Fatalf("%s %q: %t %v", pattern, input, got, err)
			}
		}
	}
}

func TestPreviewAuditBudgets(t *testing.T) {
	for _, pattern := range []string{`(a{1000}){1000}`, strings.Repeat("(", 129) + "a" + strings.Repeat(")", 129)} {
		if _, err := Compile(pattern, CompileOptions{}); err == nil {
			t.Fatal("unbounded compile accepted")
		}
	}
	p, err := Compile(`(?<x>a)`, CompileOptions{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = p.FindAll(ctx, "aaa", IterationOptions{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	_, err = p.Replace(context.Background(), "aaa", strings.Repeat("x", 100), ReplaceOptions{Dialect: LiteralTemplate, MaxBytes: 10})
	if err == nil {
		t.Fatal("unbounded replacement")
	}
}
