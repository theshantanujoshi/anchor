package regex

import (
	"context"
	"strings"
	"sync"
	"testing"
	"unsafe"
)

func TestCompileCache(t *testing.T) {
	c, e := NewCompileCache(CacheOptions{MaxEntries: 2, MaxBytes: 1 << 20})
	if e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	patterns := make(chan *Pattern, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p, e := c.Compile(context.Background(), "a+", CompileOptions{})
			if e != nil {
				t.Error(e)
			}
			patterns <- p
		}()
	}
	wg.Wait()
	close(patterns)
	var first *Pattern
	for p := range patterns {
		if first == nil {
			first = p
		}
		if p != first {
			t.Fatal("duplicate cached compile")
		}
	}
	for _, s := range []string{"b+", "c+"} {
		if _, e = c.Compile(context.Background(), s, CompileOptions{}); e != nil {
			t.Fatal(e)
		}
	}
	stats := c.Stats()
	if stats.Entries > 2 || stats.Bytes > 1<<20 || stats.InFlight != 0 {
		t.Fatal(stats)
	}
	c.Clear()
	if c.Stats().Entries != 0 {
		t.Fatal("clear retained entries")
	}
}
func TestCompileCacheOwnsBoundedSource(t *testing.T) {
	large := strings.Repeat("a", 1<<20)
	source := large[:1]
	c, _ := NewCompileCache(CacheOptions{})
	p, err := c.Compile(context.Background(), source, CompileOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if unsafe.StringData(p.source) == unsafe.StringData(source) {
		t.Fatal("cache retains caller's oversized source backing allocation")
	}
}
func BenchmarkCompileCache(b *testing.B) {
	c, _ := NewCompileCache(CacheOptions{})
	c.Compile(context.Background(), "(a|b)+", CompileOptions{})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Compile(context.Background(), "(a|b)+", CompileOptions{})
	}
}
