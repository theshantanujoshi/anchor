package native

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

func requireNode(t *testing.T) {
	t.Helper()
	b, e := exec.Command("node", "--version").Output()
	if e != nil || strings.TrimSpace(string(b)) != "v24.19.0" {
		if os.Getenv("ANCHOR_REQUIRE_NATIVE") == "1" {
			t.Fatal("Node required")
		}
		t.Skip("Node unavailable")
	}
}
func TestPoolIsolationRecovery(t *testing.T) {
	requireNode(t)
	p, e := NewPool(PoolOptions{Workers: 2, Queue: 16, MaxRequests: 3})
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 3; j++ {
				r, e := p.Call(context.Background(), Request{Op: "state", Pattern: "a", Flags: "g", Input: "a", Offset: 0}, time.Second)
				if e != nil || len(r.Spans) != 1 || r.LastIndex != 1 {
					t.Errorf("%+v %v", r, e)
				}
			}
		}()
	}
	wg.Wait()
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	_, e = p.Call(ctx, Request{Op: "search", Pattern: "(a+)+b", Input: strings.Repeat("a", 100)}, time.Second)
	if e == nil {
		t.Fatal("cancel did not terminate")
	}
	r, e := p.Call(context.Background(), Request{Op: "search", Pattern: "a", Input: "a"}, time.Second)
	if e != nil || r.Spans == nil {
		t.Fatal(r, e)
	}
	p.Close()
	if _, e = p.Call(context.Background(), Request{Op: "parse", Pattern: "a"}, time.Second); e == nil {
		t.Fatal("closed pool accepted work")
	}
}
func BenchmarkPoolWarm(b *testing.B) {
	p, _ := NewPool(PoolOptions{Workers: 1})
	defer p.Close()
	q := Request{Op: "search", Pattern: "a+", Input: "aaa"}
	p.Call(context.Background(), q, time.Second)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, e := p.Call(context.Background(), q, time.Second); e != nil {
			b.Fatal(e)
		}
	}
}
func BenchmarkPoolCold(b *testing.B) {
	q := Request{Op: "search", Pattern: "a+", Input: "aaa"}
	for i := 0; i < b.N; i++ {
		if _, e := Run(context.Background(), q, time.Second); e != nil {
			b.Fatal(e)
		}
	}
}
