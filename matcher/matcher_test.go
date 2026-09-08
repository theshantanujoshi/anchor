package matcher

import (
	"testing"

	"regex/ast"
	"regex/nfa"
)

func TestEpsilonClosureFollowsEpsilonTransitions(t *testing.T) {
	builder := nfa.NewBuilder()
	start := builder.NewState()
	middle := builder.NewState()
	accept := builder.NewState()
	literalTarget := builder.NewState()

	nfa.AddEpsilon(start, middle)
	nfa.AddEpsilon(middle, accept)
	nfa.AddEpsilon(accept, start)
	nfa.AddLiteral(middle, literalTarget, 'a')

	closure := EpsilonClosure([]*nfa.State{start})

	if len(closure) != 3 {
		t.Fatalf("expected three states in closure, got %d", len(closure))
	}

	for _, state := range []*nfa.State{start, middle, accept} {
		if !containsState(closure, state) {
			t.Fatalf("expected state %d in closure", state.ID)
		}
	}

	if containsState(closure, literalTarget) {
		t.Fatal("closure must not follow literal transitions")
	}
}

func TestEpsilonClosureIncludesEachInitialStateOnce(t *testing.T) {
	builder := nfa.NewBuilder()
	first := builder.NewState()
	second := builder.NewState()

	closure := EpsilonClosure([]*nfa.State{first, second, first})

	if len(closure) != 2 {
		t.Fatalf("expected two states in closure, got %d", len(closure))
	}
}

func TestMoveFollowsMatchingCharacterTransitions(t *testing.T) {
	builder := nfa.NewBuilder()
	start := builder.NewState()
	literalTarget := builder.NewState()
	anyTarget := builder.NewState()
	nonMatchingTarget := builder.NewState()
	epsilonTarget := builder.NewState()

	nfa.AddLiteral(start, literalTarget, 'a')
	nfa.AddAny(start, anyTarget)
	nfa.AddLiteral(start, nonMatchingTarget, 'b')
	nfa.AddEpsilon(start, epsilonTarget)

	next := Move([]*nfa.State{start}, 'a')

	if len(next) != 2 {
		t.Fatalf("expected two next states, got %d", len(next))
	}

	for _, state := range []*nfa.State{literalTarget, anyTarget} {
		if !containsState(next, state) {
			t.Fatalf("expected state %d after consuming input", state.ID)
		}
	}

	for _, state := range []*nfa.State{nonMatchingTarget, epsilonTarget} {
		if containsState(next, state) {
			t.Fatalf("did not expect state %d after consuming input", state.ID)
		}
	}
}

func TestMoveDeduplicatesTargets(t *testing.T) {
	builder := nfa.NewBuilder()
	first := builder.NewState()
	second := builder.NewState()
	target := builder.NewState()

	nfa.AddLiteral(first, target, 'a')
	nfa.AddAny(second, target)

	next := Move([]*nfa.State{first, second}, 'a')

	if len(next) != 1 || next[0] != target {
		t.Fatal("expected the shared target once")
	}
}

func TestMatchRequiresTheEntireInput(t *testing.T) {
	machine := compile(t, &ast.Literal{Value: 'a'})

	if !Match(machine, "a") {
		t.Fatal("expected matching input to be accepted")
	}

	for _, input := range []string{"", "b", "aa", "ba"} {
		if Match(machine, input) {
			t.Fatalf("expected %q not to match the entire input", input)
		}
	}
}

func TestMatchHandlesEpsilonAndWildcardTransitions(t *testing.T) {
	machine := compile(t, &ast.Concat{
		Left:  &ast.Star{Expr: &ast.Literal{Value: 'a'}},
		Right: &ast.Dot{},
	})

	for _, input := range []string{"b", "aa!", "é", "aa"} {
		if !Match(machine, input) {
			t.Fatalf("expected %q to match", input)
		}
	}

	if Match(machine, "") {
		t.Fatal("expected empty input not to match")
	}
}

func TestMatchHandlesAnchors(t *testing.T) {
	machine := compile(t, &ast.Concat{
		Left: &ast.Concat{
			Left:  &ast.StartAnchor{},
			Right: &ast.Literal{Value: 'a'},
		},
		Right: &ast.EndAnchor{},
	})

	if !Match(machine, "a") {
		t.Fatal("expected \"a\" to match ^a$")
	}

	for _, input := range []string{"", "ab", "ba"} {
		if Match(machine, input) {
			t.Fatalf("expected %q not to match ^a$", input)
		}
	}
}

func compile(t *testing.T, node ast.Node) *nfa.NFA {
	t.Helper()

	machine, err := nfa.Compile(node)
	if err != nil {
		t.Fatalf("unexpected compile error: %v", err)
	}

	return machine
}

func containsState(states []*nfa.State, wanted *nfa.State) bool {
	for _, state := range states {
		if state == wanted {
			return true
		}
	}

	return false
}
