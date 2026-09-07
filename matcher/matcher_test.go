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

func containsState(states []*nfa.State, wanted *nfa.State) bool {
	for _, state := range states {
		if state == wanted {
			return true
		}
	}

	return false
}
