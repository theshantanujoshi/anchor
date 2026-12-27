package lsp

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestLSPUnicodeAndEditing(t *testing.T) {
	source := "é😀\\w"
	offset, e := ByteOffset(source, Position{Line: 0, Character: 3})
	if e != nil || offset != 6 {
		t.Fatal(offset, e)
	}
	if _, e = ByteOffset(source, Position{Line: 0, Character: 2}); e == nil {
		t.Fatal("surrogate split accepted")
	}
	var out bytes.Buffer
	s := NewServer(&out)
	params := json.RawMessage(`{"textDocument":{"uri":"file:///a.regex","text":"é😀\\w","version":1}}`)
	if e = s.notify(Message{Method: "textDocument/didOpen", Params: params}); e != nil {
		t.Fatal(e)
	}
	hover, e := s.request(context.Background(), Message{Method: "textDocument/hover", Params: json.RawMessage(`{"textDocument":{"uri":"file:///a.regex"},"position":{"line":0,"character":3}}`)})
	if e != nil || hover == nil {
		t.Fatal(hover, e)
	}
	actions, e := s.request(context.Background(), Message{Method: "textDocument/codeAction", Params: json.RawMessage(`{"textDocument":{"uri":"file:///a.regex"},"range":{"start":{"line":0,"character":3},"end":{"line":0,"character":5}}}`)})
	b, _ := json.Marshal(actions)
	if e != nil || !strings.Contains(string(b), "A-Za-z") {
		t.Fatal(string(b), e)
	}
	change := json.RawMessage(`{"textDocument":{"uri":"file:///a.regex","version":2},"contentChanges":[{"text":"("}]}`)
	if e = s.notify(Message{Method: "textDocument/didChange", Params: change}); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(out.String(), "unexpected_token") {
		t.Fatal(out.String())
	}
}
func TestLSPFraming(t *testing.T) {
	var input bytes.Buffer
	b := []byte(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
	writer := NewServer(&input)
	writer.send(json.RawMessage(b))
	var output bytes.Buffer
	if e := Serve(context.Background(), &input, &output); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(output.String(), "positionEncoding") {
		t.Fatal(output.String())
	}
}
