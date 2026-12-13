package lexer

import "testing"

func TestTokenByteSpans(t *testing.T) {
	input := "é\\*[界]"
	l := New(input)
	for _, want := range []string{"é", "\\*", "[界]", ""} {
		token := l.NextToken()
		if got := input[token.Start:token.End]; got != want {
			t.Fatalf("span [%d,%d) = %q, want %q", token.Start, token.End, got, want)
		}
	}
	if token := l.NextToken(); token.Start != len(input) || token.End != len(input) {
		t.Fatal(token)
	}
}

func TestInvalidUTF8ByteSpan(t *testing.T) {
	l := New(string([]byte{0xff, 'a'}))
	if token := l.NextToken(); token.Start != 0 || token.End != 1 {
		t.Fatal(token)
	}
	if token := l.NextToken(); token.Start != 1 || token.End != 2 {
		t.Fatal(token)
	}
}
