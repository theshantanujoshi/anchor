// Package syntax preserves source spelling independently from semantic AST
// normalization. Incomplete patterns remain editable and never imply execution.
package syntax

import (
	"fmt"
	"github.com/theshantanujoshi/anchor/ast"
	"github.com/theshantanujoshi/anchor/lexer"
	"github.com/theshantanujoshi/anchor/parser"
	"strings"
	"unicode/utf8"
)

type Token struct {
	Kind string
	Span ast.Span
	Text string
}
type Node struct {
	Kind     string
	Span     ast.Span
	Children []*Node
	Token    *Token
}
type Tree struct {
	Schema       string
	Source       string
	Dialect      parser.Dialect
	Root         *Node
	Tokens       []Token
	Diagnostics  []*parser.Diagnostic
	Reparsed     ast.Span
	ReusedTokens int
	Version      int
}

func Parse(source string, options parser.Options) (*Tree, error) {
	if len(source) > 4096 {
		return nil, fmt.Errorf("pattern_limit")
	}
	if !utf8.ValidString(source) {
		return nil, fmt.Errorf("invalid_utf8")
	}
	dialect := options.Dialect
	if dialect == "" {
		dialect = parser.Project
	}
	tree := &Tree{Schema: "anchor.syntax/v1", Source: source, Dialect: dialect, Root: &Node{Kind: "Pattern", Span: ast.Span{Start: 0, End: len(source)}}, Reparsed: ast.Span{Start: 0, End: len(source)}}
	if dialect != parser.Project && dialect != parser.Baseline && dialect != parser.Go {
		return nil, fmt.Errorf("unsupported_native_syntax_tree")
	}
	// Go syntax comments/quoting are retained verbatim even where the project
	// lexer cannot classify them; classification is lexical, validation is native.
	lex := lexer.NewStrict(source)
	if dialect == parser.Baseline {
		lex = lexer.New(source)
	}
	cursor := 0
	stack := []*Node{tree.Root}
	appendToken := func(token Token) {
		tree.Tokens = append(tree.Tokens, token)
		copy := token
		leaf := &Node{Kind: "Token", Span: token.Span, Token: &copy}
		parent := stack[len(stack)-1]
		parent.Children = append(parent.Children, leaf)
	}
	for {
		tok := lex.NextToken()
		if tok.Type == lexer.TokenEOF {
			break
		}
		if tok.Start > cursor {
			appendToken(Token{Kind: "Trivia", Span: ast.Span{Start: cursor, End: tok.Start}, Text: source[cursor:tok.Start]})
		}
		text := source[tok.Start:tok.End]
		if tok.Type == lexer.TokenLParen {
			g := &Node{Kind: "Group", Span: ast.Span{Start: tok.Start, End: len(source)}}
			parent := stack[len(stack)-1]
			parent.Children = append(parent.Children, g)
			stack = append(stack, g)
		}
		appendToken(Token{Kind: fmt.Sprint(tok.Type), Span: ast.Span{Start: tok.Start, End: tok.End}, Text: text})
		cursor = tok.End
		if tok.Type == lexer.TokenRParen && len(stack) > 1 {
			stack[len(stack)-1].Span.End = tok.End
			stack = stack[:len(stack)-1]
		}
	}
	if cursor < len(source) {
		appendToken(Token{Kind: "Unparsed", Span: ast.Span{Start: cursor, End: len(source)}, Text: source[cursor:]})
	}
	if _, e := parser.Parse(source, options); e != nil {
		if d, ok := e.(*parser.Diagnostic); ok {
			tree.Diagnostics = append(tree.Diagnostics, d)
		} else {
			tree.Diagnostics = append(tree.Diagnostics, &parser.Diagnostic{Code: "invalid_syntax", Message: e.Error()})
		}
	}
	return tree, nil
}
func (t *Tree) RoundTrip() string {
	var b strings.Builder
	for _, token := range t.Tokens {
		b.WriteString(token.Text)
	}
	return b.String()
}
func (t *Tree) Apply(start, end int, text string, options parser.Options) (*Tree, error) {
	if start < 0 || end < start || end > len(t.Source) || !utf8.ValidString(t.Source[:start]) || !utf8.ValidString(t.Source[:end]) || !utf8.ValidString(text) {
		return nil, fmt.Errorf("invalid_edit")
	}
	next, e := Parse(t.Source[:start]+text+t.Source[end:], options)
	if e != nil {
		return nil, e
	}
	// Semantic capture numbering and inline flags can affect the whole suffix.
	// Reuse identical prefix token records; revalidate the enclosing pattern.
	for i, token := range t.Tokens {
		if token.Span.End > start || i >= len(next.Tokens) || token != next.Tokens[i] {
			break
		}
		next.Tokens[i] = token
		next.ReusedTokens++
	}
	next.Reparsed = ast.Span{Start: 0, End: len(next.Source)}
	next.Version = t.Version + 1
	return next, nil
}
