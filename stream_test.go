package regex

import (
	"context"
	"io"
	"reflect"
	"strings"
	"testing"
)

type chunkReader struct {
	data  []byte
	chunk int
}

func (r *chunkReader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}
	n := min(len(p), r.chunk, len(r.data))
	copy(p, r.data[:n])
	r.data = r.data[n:]
	return n, nil
}
func TestStreamPartitions(t *testing.T) {
	for _, pattern := range []string{"aba", "é界", "😀"} {
		p, e := Compile(pattern, CompileOptions{})
		if e != nil {
			t.Fatal(e)
		}
		input := "éaba界aba😀é界"
		want, e := p.FindAll(context.Background(), input, IterationOptions{})
		if e != nil {
			t.Fatal(e)
		}
		for chunk := 1; chunk < 8; chunk++ {
			got, e := p.FindAllReader(context.Background(), &chunkReader{data: []byte(input), chunk: chunk}, StreamOptions{})
			if e != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("%s chunk%d: %v %v", pattern, chunk, got, e)
			}
		}
	}
	p, _ := Compile("a+", CompileOptions{})
	if _, e := p.FindAllReader(context.Background(), strings.NewReader("aaa"), StreamOptions{}); e == nil {
		t.Fatal("unbounded streaming syntax accepted")
	}
}
func BenchmarkStreamLiteral(b *testing.B) {
	p, _ := Compile("ab", CompileOptions{})
	input := strings.Repeat("x", 1<<16) + "ab"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		p.FindAllReader(context.Background(), strings.NewReader(input), StreamOptions{})
	}
}
