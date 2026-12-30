package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/theshantanujoshi/anchor/parser"
	"github.com/theshantanujoshi/anchor/syntax"
	"io"
	"strconv"
	"strings"
	"sync"
)

type Message struct {
	JSONRPC string
	ID      json.RawMessage
	Method  string
	Params  json.RawMessage
}
type document struct {
	text    string
	version int
	tree    *syntax.Tree
	options parser.Options
}
type Server struct {
	mu        sync.Mutex
	writeMu   sync.Mutex
	documents map[string]document
	requests  map[string]context.CancelFunc
	out       io.Writer
}

func NewServer(out io.Writer) *Server {
	return &Server{documents: map[string]document{}, requests: map[string]context.CancelFunc{}, out: out}
}
func (s *Server) send(value any) error {
	b, e := json.Marshal(value)
	if e != nil {
		return e
	}
	if len(b) > 1<<20 {
		return fmt.Errorf("lsp_output_limit")
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if _, e = fmt.Fprintf(s.out, "Content-Length: %d\r\n\r\n", len(b)); e != nil {
		return e
	}
	_, e = s.out.Write(b)
	return e
}
func (s *Server) reply(id json.RawMessage, result any, err error) {
	msg := map[string]any{"jsonrpc": "2.0", "id": id}
	if err != nil {
		code := -32602
		if errors.Is(err, context.Canceled) {
			code = -32800
		}
		msg["error"] = map[string]any{"code": code, "message": err.Error()}
	} else {
		msg["result"] = result
	}
	s.send(msg)
}
func (s *Server) diagnostics(uri string, d document) {
	out := []any{}
	for _, e := range d.tree.Diagnostics {
		start, end := e.Start, e.End
		if start < 0 || end < start || end > len(d.text) {
			start, end = 0, 0
		}
		out = append(out, map[string]any{"range": spanRange(d.text, start, end), "severity": 1, "code": e.Code, "source": "anchor", "message": e.Message})
	}
	s.send(map[string]any{"jsonrpc": "2.0", "method": "textDocument/publishDiagnostics", "params": map[string]any{"uri": uri, "version": d.version, "diagnostics": out}})
}
func (s *Server) notify(m Message) error {
	switch m.Method {
	case "$/cancelRequest":
		var p struct{ ID json.RawMessage }
		if json.Unmarshal(m.Params, &p) != nil {
			return nil
		}
		s.mu.Lock()
		if cancel := s.requests[string(p.ID)]; cancel != nil {
			cancel()
		}
		s.mu.Unlock()
	case "textDocument/didOpen":
		var p struct {
			TextDocument struct {
				URI, Text  string
				LanguageID string
				Version    int
			}
		}
		if e := json.Unmarshal(m.Params, &p); e != nil {
			return e
		}
		options := parser.Options{Dialect: parser.Project}
		switch p.TextDocument.LanguageID {
		case "", "regex", "anchor-project":
		case "anchor-go":
			options.Dialect = parser.Go
		default:
			return fmt.Errorf("unsupported_document_profile")
		}
		tree, e := syntax.Parse(p.TextDocument.Text, options)
		if e != nil {
			return e
		}
		d := document{text: p.TextDocument.Text, version: p.TextDocument.Version, tree: tree, options: options}
		s.mu.Lock()
		if len(s.documents) >= 100 {
			s.mu.Unlock()
			return fmt.Errorf("document_limit")
		}
		s.documents[p.TextDocument.URI] = d
		s.mu.Unlock()
		s.diagnostics(p.TextDocument.URI, d)
	case "textDocument/didChange":
		var p struct {
			TextDocument struct {
				URI     string
				Version int
			}
			ContentChanges []struct {
				Range *Range
				Text  string
			}
		}
		if e := json.Unmarshal(m.Params, &p); e != nil {
			return e
		}
		s.mu.Lock()
		d, ok := s.documents[p.TextDocument.URI]
		s.mu.Unlock()
		if !ok || p.TextDocument.Version <= d.version {
			return nil
		}
		for _, edit := range p.ContentChanges {
			start, end := 0, len(d.text)
			var e error
			if edit.Range != nil {
				start, e = ByteOffset(d.text, edit.Range.Start)
				if e != nil {
					return e
				}
				end, e = ByteOffset(d.text, edit.Range.End)
				if e != nil {
					return e
				}
			}
			tree, e := d.tree.Apply(start, end, edit.Text, d.options)
			if e != nil {
				return e
			}
			d.tree = tree
			d.text = tree.Source
		}
		d.version = p.TextDocument.Version
		s.mu.Lock()
		s.documents[p.TextDocument.URI] = d
		s.mu.Unlock()
		s.diagnostics(p.TextDocument.URI, d)
	case "textDocument/didClose":
		var p struct{ TextDocument struct{ URI string } }
		json.Unmarshal(m.Params, &p)
		s.mu.Lock()
		delete(s.documents, p.TextDocument.URI)
		s.mu.Unlock()
	}
	return nil
}
func (s *Server) request(ctx context.Context, m Message) (any, error) {
	if m.Method == "initialize" {
		return map[string]any{"capabilities": map[string]any{"positionEncoding": "utf-16", "textDocumentSync": 2, "hoverProvider": true, "completionProvider": map[string]any{}, "codeActionProvider": true}, "serverInfo": map[string]string{"name": "anchor-lsp", "version": "preview"}}, nil
	}
	if m.Method == "shutdown" {
		return nil, nil
	}
	var p struct {
		TextDocument struct{ URI string }
		Position     Position
		Range        Range
	}
	if e := json.Unmarshal(m.Params, &p); e != nil {
		return nil, e
	}
	s.mu.Lock()
	d, ok := s.documents[p.TextDocument.URI]
	s.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("unknown_document")
	}
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	result := any(nil)
	switch m.Method {
	case "textDocument/hover":
		offset, e := ByteOffset(d.text, p.Position)
		if e != nil {
			return nil, e
		}
		for _, token := range d.tree.Tokens {
			if offset >= token.Span.Start && offset < token.Span.End {
				result = map[string]any{"contents": map[string]string{"kind": "plaintext", "value": "Anchor " + string(d.options.Dialect) + " token: " + token.Text + "\nOriginal bytes; no match execution while editing."}, "range": spanRange(d.text, token.Span.Start, token.Span.End)}
				break
			}
		}
	case "textDocument/completion":
		result = []any{map[string]any{"label": "Named capture", "insertText": "(?<name>expression)", "kind": 15}, map[string]any{"label": "Unicode letters", "insertText": "\\p{L}", "kind": 15}, map[string]any{"label": "Noncapturing group", "insertText": "(?:expression)", "kind": 15}}
	case "textDocument/codeAction":
		offset, e := ByteOffset(d.text, p.Range.Start)
		if e != nil {
			return nil, e
		}
		actions := []any{}
		for _, token := range d.tree.Tokens {
			if token.Text == "\\w" && offset >= token.Span.Start && offset < token.Span.End {
				actions = append(actions, map[string]any{"title": "Expand ASCII word shorthand (preview edit)", "kind": "refactor.rewrite", "edit": map[string]any{"changes": map[string]any{p.TextDocument.URI: []any{map[string]any{"range": spanRange(d.text, token.Span.Start, token.Span.End), "newText": "[A-Za-z0-9_]"}}}}})
			}
		}
		result = actions
	default:
		return nil, fmt.Errorf("unsupported_method")
	}
	s.mu.Lock()
	latest, exists := s.documents[p.TextDocument.URI]
	s.mu.Unlock()
	if !exists || latest.version != d.version {
		return nil, context.Canceled
	}
	return result, ctx.Err()
}
func readMessage(reader *bufio.Reader) (Message, error) {
	length := -1
	headerBytes := 0
	for {
		lineBytes, e := reader.ReadSlice('\n')
		if e != nil {
			return Message{}, e
		}
		line := string(lineBytes)
		headerBytes += len(line)
		if headerBytes > 8192 {
			return Message{}, fmt.Errorf("header_limit")
		}
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		if strings.HasPrefix(strings.ToLower(line), "content-length:") {
			if length != -1 {
				return Message{}, fmt.Errorf("duplicate_content_length")
			}
			length, e = strconv.Atoi(strings.TrimSpace(strings.SplitN(line, ":", 2)[1]))
			if e != nil {
				return Message{}, e
			}
		}
	}
	if length < 0 || length > 1<<20 {
		return Message{}, fmt.Errorf("message_limit")
	}
	b := make([]byte, length)
	if _, e := io.ReadFull(reader, b); e != nil {
		return Message{}, e
	}
	var m Message
	e := json.Unmarshal(b, &m)
	return m, e
}
func Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	s := NewServer(out)
	reader := bufio.NewReaderSize(in, 8192)
	var wg sync.WaitGroup
	defer func() {
		s.mu.Lock()
		for _, cancel := range s.requests {
			cancel()
		}
		s.mu.Unlock()
		wg.Wait()
	}()
	for {
		if e := ctx.Err(); e != nil {
			return e
		}
		m, e := readMessage(reader)
		if e == io.EOF {
			return nil
		}
		if e != nil {
			return e
		}
		if m.Method == "exit" {
			return nil
		}
		if len(m.ID) == 0 {
			if e = s.notify(m); e != nil {
				s.send(map[string]any{"jsonrpc": "2.0", "method": "window/logMessage", "params": map[string]any{"type": 1, "message": e.Error()}})
			}
			continue
		}
		s.mu.Lock()
		if len(s.requests) >= 32 {
			s.mu.Unlock()
			s.reply(m.ID, nil, fmt.Errorf("request_limit"))
			continue
		}
		requestCtx, cancel := context.WithCancel(ctx)
		s.requests[string(m.ID)] = cancel
		s.mu.Unlock()
		wg.Add(1)
		go func(m Message) {
			defer wg.Done()
			defer cancel()
			result, e := s.request(requestCtx, m)
			s.reply(m.ID, result, e)
			s.mu.Lock()
			delete(s.requests, string(m.ID))
			s.mu.Unlock()
		}(m)
	}
}
