package explain

import (
	"bytes"
	"encoding/json"
	"github.com/theshantanujoshi/anchor/parser"
	"strings"
	"testing"
)

func TestExplain(t *testing.T) {
	e, err := Describe(`(?<word>a+)(?=b)`, parser.Options{})
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(e)
	f, _ := Describe(`(?<word>a+)(?=b)`, parser.Options{})
	b, _ := json.Marshal(f)
	if !bytes.Equal(a, b) || !strings.Contains(e.Text(), "Lookahead") || !e.Capabilities.ExecutionEligible {
		t.Fatal(e.Text())
	}
	if strings.Contains(e.Text(), "unavailable") {
		t.Fatal("supported node unexplained")
	}
}
