package nfa

import (
	"testing"

	"github.com/theshantanujoshi/anchor/ast"
)

func TestCompileBasicNodes(t *testing.T) {
	t.Run("literal", func(t *testing.T) {
		compiler := NewCompiler()

		machine, err := compiler.Compile(
			&ast.Literal{Value: 'a'},
		)
		if err != nil {
			t.Fatalf("unexpected compile error: %v", err)
		}
		if len(machine.Start.Transitions) != 1 {
			t.Fatal("expected one transition")
		}

		transition := machine.Start.Transitions[0]

		if transition.Type != TransitionLiteral ||
			transition.Value != 'a' ||
			transition.To != machine.Accept {
			t.Fatal("unexpected literal NFA")
		}
	})

	t.Run("dot", func(t *testing.T) {
		compiler := NewCompiler()

		machine, err := compiler.Compile(&ast.Dot{})
		if err != nil {
			t.Fatalf("unexpected compile error: %v", err)
		}

		if len(machine.Start.Transitions) != 1 {
			t.Fatal("expected one transition")
		}

		transition := machine.Start.Transitions[0]

		if transition.Type != TransitionAny ||
			transition.To != machine.Accept {
			t.Fatal("unexpected dot NFA")
		}
	})

	t.Run("char class", func(t *testing.T) {
		compiler := NewCompiler()

		machine, err := compiler.Compile(&ast.CharClass{
			Ranges: []ast.CharRange{{Lo: 'a', Hi: 'z'}},
		})
		if err != nil {
			t.Fatalf("unexpected compile error: %v", err)
		}

		if len(machine.Start.Transitions) != 1 {
			t.Fatal("expected one transition")
		}

		transition := machine.Start.Transitions[0]

		if transition.Type != TransitionCharClass ||
			transition.To != machine.Accept ||
			len(transition.Ranges) != 1 ||
			transition.Ranges[0] != (Range{Lo: 'a', Hi: 'z'}) ||
			transition.Negated {
			t.Fatal("unexpected char class NFA")
		}
	})

	t.Run("negated char class", func(t *testing.T) {
		compiler := NewCompiler()

		machine, err := compiler.Compile(&ast.CharClass{
			Ranges:  []ast.CharRange{{Lo: 'a', Hi: 'z'}},
			Negated: true,
		})
		if err != nil {
			t.Fatalf("unexpected compile error: %v", err)
		}

		transition := machine.Start.Transitions[0]

		if transition.Type != TransitionCharClass || !transition.Negated {
			t.Fatal("expected negated char class NFA")
		}
	})

	t.Run("start anchor", func(t *testing.T) {
		compiler := NewCompiler()

		machine, err := compiler.Compile(&ast.StartAnchor{})
		if err != nil {
			t.Fatalf("unexpected compile error: %v", err)
		}

		transition := machine.Start.Transitions[0]

		if transition.Type != TransitionStartAnchor || transition.To != machine.Accept {
			t.Fatal("unexpected start anchor NFA")
		}
	})

	t.Run("end anchor", func(t *testing.T) {
		compiler := NewCompiler()

		machine, err := compiler.Compile(&ast.EndAnchor{})
		if err != nil {
			t.Fatalf("unexpected compile error: %v", err)
		}

		transition := machine.Start.Transitions[0]

		if transition.Type != TransitionEndAnchor || transition.To != machine.Accept {
			t.Fatal("unexpected end anchor NFA")
		}
	})
}

func TestCompileConcat(t *testing.T) {
	compiler := NewCompiler()

	node := &ast.Concat{
		Left:  &ast.Literal{Value: 'a'},
		Right: &ast.Literal{Value: 'b'},
	}

	machine, err := compiler.Compile(node)
	if err != nil {
		t.Fatalf("unexpected compile error: %v", err)
	}

	if len(machine.Start.Transitions) != 1 {
		t.Fatal("expected literal a transition")
	}

	first := machine.Start.Transitions[0]
	if first.Type != TransitionLiteral ||
		first.Value != 'a' {
		t.Fatal("unexpected first literal transition")
	}

	if len(first.To.Transitions) != 1 {
		t.Fatal("expected epsilon transition after literal a")
	}

	epsilon := first.To.Transitions[0]
	if epsilon.Type != TransitionEpsilon {
		t.Fatal("expected epsilon transition")
	}

	secondStart := epsilon.To
	if len(secondStart.Transitions) != 1 {
		t.Fatal("expected literal b transition")
	}

	second := secondStart.Transitions[0]
	if second.Type != TransitionLiteral ||
		second.Value != 'b' ||
		second.To != machine.Accept {
		t.Fatal("unexpected concatenated NFA")
	}
}

func TestCompileAlternation(t *testing.T) {
	compiler := NewCompiler()

	node := &ast.Alternation{
		Left:  &ast.Literal{Value: 'a'},
		Right: &ast.Literal{Value: 'b'},
	}

	machine, err := compiler.Compile(node)
	if err != nil {
		t.Fatalf("unexpected compile error: %v", err)
	}

	if len(machine.Start.Transitions) != 2 {
		t.Fatal("expected two epsilon branches from start")
	}

	for _, transition := range machine.Start.Transitions {
		if transition.Type != TransitionEpsilon {
			t.Fatal("expected epsilon transition from an alternation start")
		}
	}
}

func TestCompileQuantifiers(t *testing.T) {
	tests := []struct {
		name string
		node ast.Node
	}{
		{
			name: "star",
			node: &ast.Star{
				Expr: &ast.Literal{Value: 'a'},
			},
		},
		{
			name: "plus",
			node: &ast.Plus{
				Expr: &ast.Literal{Value: 'a'},
			},
		},
		{
			name: "question",
			node: &ast.Question{
				Expr: &ast.Literal{Value: 'a'},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compiler := NewCompiler()

			machine, err := compiler.Compile(tt.node)
			if err != nil {
				t.Fatalf("unexpected compile error: %v", err)
			}

			if machine.Start == nil || machine.Accept == nil {
				t.Fatal("expected valid start and accept states")
			}
		})
	}
}
