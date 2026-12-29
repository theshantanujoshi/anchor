package benchmarks_test

import (
	"context"
	regex "github.com/theshantanujoshi/anchor"
	"runtime"
	"strings"
	"testing"
)

func BenchmarkWorkloads(b *testing.B) {
	b.Logf("Go=%s OS=%s arch=%s", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	for _, work := range []struct {
		name, pattern, input string
		optimize             bool
	}{
		{"failure-baseline", "needle(a+)", strings.Repeat("x", 4096), false},
		{"failure-prefix", "needle(a+)", strings.Repeat("x", 4096), true},
		{"unicode-captures", "(é|界)+", strings.Repeat("é界", 100), false},
		{"success", "(a|ab)+b", strings.Repeat("ab", 100), false},
	} {
		b.Run(work.name, func(b *testing.B) {
			p, e := regex.Compile(work.pattern, regex.CompileOptions{Policy: regex.First, EnableOptimizations: work.optimize})
			if e != nil {
				b.Fatal(e)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, e := p.Search(work.input); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
	b.Run("compile", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, e := regex.Compile("(a|b){1,10}", regex.CompileOptions{}); e != nil {
				b.Fatal(e)
			}
		}
	})
	b.Run("extraction", func(b *testing.B) {
		p, _ := regex.Compile("(a)+", regex.CompileOptions{})
		input := strings.Repeat("aaa ", 100)
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, e := p.FindAll(context.Background(), input, regex.IterationOptions{}); e != nil {
				b.Fatal(e)
			}
		}
	})
}
func TestAllocationBudget(t *testing.T) {
	p, e := regex.Compile("needle(a+)", regex.CompileOptions{EnableOptimizations: true})
	if e != nil {
		t.Fatal(e)
	}
	input := strings.Repeat("x", 4096)
	allocations := testing.AllocsPerRun(5, func() {
		m, e := p.Search(input)
		if e != nil || m != nil {
			t.Fatal(m, e)
		}
	})
	if allocations > 16 {
		t.Fatalf("prefix-rejection allocation regression: %f", allocations)
	}
}
