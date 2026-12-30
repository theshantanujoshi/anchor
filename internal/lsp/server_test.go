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

func TestLSPTokenBoundary(t *testing.T) {
	s := NewServer(&bytes.Buffer{})
	err := s.notify(Message{Method: "textDocument/didOpen", Params: json.RawMessage(`{"textDocument":{"uri":"file:///boundary.regex","text":"ab\\w!","version":1}}`)})
	if err != nil {
		t.Fatal(err)
	}
	hover, err := s.request(context.Background(), Message{Method: "textDocument/hover", Params: json.RawMessage(`{"textDocument":{"uri":"file:///boundary.regex"},"position":{"line":0,"character":1}}`)})
	b, _ := json.Marshal(hover)
	if err != nil || !strings.Contains(string(b), "token: b") {
		t.Fatal(string(b), err)
	}
	actions, err := s.request(context.Background(), Message{Method: "textDocument/codeAction", Params: json.RawMessage(`{"textDocument":{"uri":"file:///boundary.regex"},"range":{"start":{"line":0,"character":4},"end":{"line":0,"character":4}}}`)})
	b, _ = json.Marshal(actions)
	if err != nil || string(b) != "[]" {
		t.Fatal(string(b), err)
	}
}

func TestLSPGoDocumentProfile(t *testing.T) {
	s := NewServer(&bytes.Buffer{})
	err := s.notify(Message{Method: "textDocument/didOpen", Params: json.RawMessage(`{"textDocument":{"uri":"file:///go.regex","languageId":"anchor-go","text":"\\Q.\\E","version":1}}`)})
	if err != nil {
		t.Fatal(err)
	}
	if s.documents["file:///go.regex"].options.Dialect != "go-1.26" || len(s.documents["file:///go.regex"].tree.Diagnostics) != 0 {
		t.Fatal("Go document was parsed with project syntax")
	}
}

func TestLSPStaleChangesAndCancellation(t *testing.T) {
	s := NewServer(&bytes.Buffer{})
	if err := s.notify(Message{Method: "textDocument/didOpen", Params: json.RawMessage(`{"textDocument":{"uri":"file:///a.regex","text":"a","version":2}}`)}); err != nil {
		t.Fatal(err)
	}
	if err := s.notify(Message{Method: "textDocument/didChange", Params: json.RawMessage(`{"textDocument":{"uri":"file:///a.regex","version":1},"contentChanges":[{"text":"("}]}`)}); err != nil {
		t.Fatal(err)
	}
	if s.documents["file:///a.regex"].text != "a" {
		t.Fatal("stale edit replaced newer document")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := s.request(ctx, Message{Method: "textDocument/hover", Params: json.RawMessage(`{"textDocument":{"uri":"file:///a.regex"},"position":{"line":0,"character":0}}`)})
	if err != context.Canceled {
		t.Fatal(err)
	}
}
