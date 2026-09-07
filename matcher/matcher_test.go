package matcher

import (
	"testing"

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

func containsState(states []*nfa.State, wanted *nfa.State) bool {
	for _, state := range states {
		if state == wanted {
			return true
		}
	}

	return false
}
