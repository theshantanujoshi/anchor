package ast

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

type Span struct {
	Start int `json:"start"`
	End   int `json:"end"`
}
type JSONNode struct {
	Kind       string         `json:"kind"`
	Span       *Span          `json:"span"`
	Attributes map[string]any `json:"attributes,omitempty"`
	Children   []JSONNode     `json:"children,omitempty"`
}
type Document struct {
	Schema  string   `json:"schema"`
	Dialect string   `json:"dialect"`
	Flags   string   `json:"flags,omitempty"`
	Source  string   `json:"source"`
	Root    JSONNode `json:"root"`
}

const MaxJSONBytes = 1 << 20

func JSONTree(n Node, spans map[Node]Span) (JSONNode, error) { return jsonTree(n, spans, 0) }
func jsonTree(n Node, spans map[Node]Span, depth int) (JSONNode, error) {
	if n == nil || depth > 4096 {
		return JSONNode{}, fmt.Errorf("ast_depth_limit")
	}
	if reflect.ValueOf(n).Kind() != reflect.Pointer || reflect.ValueOf(n).IsNil() {
		return JSONNode{}, fmt.Errorf("unsupported_ast_node")
	}
	v := JSONNode{Kind: reflect.TypeOf(n).Elem().Name(), Attributes: map[string]any{}}
	if s, ok := spans[n]; ok {
		v.Span = &s
	}
	switch x := n.(type) {
	case *Literal:
		v.Attributes["value"] = string(x.Value)
	case *Group:
		v.Attributes["index"] = x.Index
		v.Attributes["name"] = x.Name
		v.Attributes["flags"] = x.Flags
	case *Repeat:
		v.Attributes["min"] = x.Min
		v.Attributes["max"] = x.Max
		v.Attributes["lazy"] = x.Lazy
	case *Star:
		v.Attributes["lazy"] = x.Lazy
	case *Plus:
		v.Attributes["lazy"] = x.Lazy
	case *Question:
		v.Attributes["lazy"] = x.Lazy
	case *CharClass:
		v.Attributes["ranges"] = x.Ranges
		v.Attributes["negated"] = x.Negated
		v.Attributes["property"] = x.Property
	case *Boundary:
		v.Attributes["negative"] = x.Negative
	case *Lookahead:
		v.Attributes["negative"] = x.Negative
	case *Lookbehind:
		v.Attributes["negative"] = x.Negative
	case *StartAnchor:
		v.Attributes["multiline"] = x.Multiline
	case *EndAnchor:
		v.Attributes["multiline"] = x.Multiline
	case *Backreference:
		v.Attributes["index"] = x.Index
		v.Attributes["name"] = x.Name
		v.Attributes["ignore_case"] = x.IgnoreCase
	case *FlagDirective:
		v.Attributes["flags"] = x.Spec
	case *Native:
		v.Attributes["profile"] = x.Profile
		v.Attributes["flags"] = x.Flags
		v.Attributes["source"] = x.Pattern
		v.Attributes["captures"] = x.Captures
	case *Atomic, *Possessive, *Concat, *Alternation, *Dot, *Empty:
	default:
		return v, fmt.Errorf("unsupported_ast_node")
	}
	for _, c := range Children(n) {
		child, e := jsonTree(c, spans, depth+1)
		if e != nil {
			return v, e
		}
		v.Children = append(v.Children, child)
	}
	return v, nil
}
func (d Document) JSON() ([]byte, error) {
	budget := len(d.Source) + len(d.Dialect) + len(d.Flags) + 128
	var count func(JSONNode, int) error
	count = func(n JSONNode, depth int) error {
		if depth > 4096 {
			return fmt.Errorf("ast_depth_limit")
		}
		attrs, e := json.MarshalIndent(n.Attributes, "", strings.Repeat(" ", min(depth*2, 8192)))
		if e != nil {
			return e
		}
		budget += len(attrs) + len(n.Kind) + depth*16 + 192
		if budget > MaxJSONBytes {
			return fmt.Errorf("ast_output_limit")
		}
		for _, c := range n.Children {
			if e = count(c, depth+1); e != nil {
				return e
			}
		}
		return nil
	}
	if e := count(d.Root, 0); e != nil {
		return nil, e
	}
	b, e := json.MarshalIndent(d, "", "  ")
	if len(b) > MaxJSONBytes {
		return nil, fmt.Errorf("ast_output_limit")
	}
	return b, e
}
