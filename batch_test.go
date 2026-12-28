package regex

import (
	"context"
	"strings"
	"testing"
)

func TestFileBatchJSONL(t *testing.T) {
	p, _ := Compile("界", CompileOptions{})
	r, e := p.Scan(context.Background(), "sample", strings.NewReader("é界\r\n界\n"), ScanOptions{})
	if e != nil || len(r) != 2 || r[0].Start != 2 || r[0].Column != 2 || r[1].Start != 7 || r[1].Line != 2 {
		t.Fatalf("%+v %v", r, e)
	}
	_, e = p.Scan(context.Background(), "sample", strings.NewReader(strings.Repeat("a", 100)), ScanOptions{MaxRecordBytes: 10})
	if e == nil {
		t.Fatal("record cap ignored")
	}
}
