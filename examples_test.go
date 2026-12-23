package regex_test

import (
	"context"
	"fmt"
	"github.com/theshantanujoshi/anchor"
	"github.com/theshantanujoshi/anchor/compat"
	"github.com/theshantanujoshi/anchor/explain"
	"github.com/theshantanujoshi/anchor/parser"
)

func Example_workflows() {
	ctx := context.Background()
	d, _ := parser.ParseDocument(`(?<x>a+)`, regex.Options{})
	fmt.Println(d.Schema)
	r, _ := regex.Analyze(`a+`, regex.Options{})
	fmt.Println(r.ExecutionBackend)
	p, _ := regex.Compile(`(?<x>a+)`, regex.CompileOptions{Policy: regex.First})
	m, _ := p.SearchContext(ctx, "éaaa")
	c, _ := p.NamedCapture(m, "x")
	fmt.Println(c.Start, c.End)
	all, _ := p.FindAll(ctx, "a aa", regex.IterationOptions{})
	fmt.Println(len(all))
	text, _ := p.Replace(ctx, "aaa", `${x}!`, regex.ReplaceOptions{Dialect: regex.BracedTemplate})
	fmt.Println(text)
	sep, _ := regex.Compile(`,`, regex.CompileOptions{})
	fields, _ := sep.Split(ctx, "a,b", regex.SplitOptions{})
	fmt.Println(fields)
	e, _ := explain.Describe(`a+`, regex.Options{})
	fmt.Println(e.Root.Kind)
	tr, _ := compat.Translate(`a+`, regex.Options{}, regex.Go)
	fmt.Println(tr.Options.Dialect)
	// Output:
	// anchor.ast/v1
	// nfa
	// 2 5
	// 2
	// aaa!
	// [a b]
	// Plus
	// go-1.26
}
