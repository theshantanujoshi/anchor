package matcher

// Package matcher implements matching algorithms over NFAs. It exposes
// functionality to run an NFA against input and check for acceptance.

import (
	"context"
	"github.com/theshantanujoshi/anchor/nfa"
)

// EpsilonClosure returns the states reachable from states by taking zero or
// more epsilon transitions. Each reachable state appears at most once.
func EpsilonClosure(states []*nfa.State) []*nfa.State {
	return epsilonClosureAt(states, assertionContext{})
}

// epsilonClosureAt follows epsilon transitions and assertions satisfied by
// the current input position, including LF line and ASCII word boundaries.
func epsilonClosureAt(states []*nfa.State, ctx assertionContext) []*nfa.State {
	closure := make([]*nfa.State, 0, len(states))
	seen := make(map[*nfa.State]bool)

	for _, state := range states {
		if state == nil || seen[state] {
			continue
		}

		seen[state] = true
		closure = append(closure, state)
	}

	for index := 0; index < len(closure); index++ {
		state := closure[index]

		for _, transition := range state.Transitions {
			followable := assertionAllows(transition, ctx)

			if !followable || transition.To == nil || seen[transition.To] {
				continue
			}

			seen[transition.To] = true
			closure = append(closure, transition.To)
		}
	}

	return closure
}

// Move returns the states reached after consuming input from states. It
// follows matching literal and wildcard transitions, but not epsilon ones.
func Move(states []*nfa.State, input rune) []*nfa.State {
	next := make([]*nfa.State, 0)
	seen := make(map[*nfa.State]bool)

	for _, state := range states {
		if state == nil {
			continue
		}

		for _, transition := range state.Transitions {
			if !transitionMatches(transition, input) || transition.To == nil || seen[transition.To] {
				continue
			}

			seen[transition.To] = true
			next = append(next, transition.To)
		}
	}

	return next
}

// transitionMatches reports whether transition consumes input.
func transitionMatches(transition nfa.Transition, input rune) bool {
	switch transition.Type {
	case nfa.TransitionAny:
		return true

	case nfa.TransitionLiteral:
		return transition.Value == input

	case nfa.TransitionCharClass:
		matched := false

		for _, r := range transition.Ranges {
			if input >= r.Lo && input <= r.Hi {
				matched = true
				break
			}
		}

		if transition.Negated {
			return !matched
		}

		return matched

	default:
		return false
	}
}

// Match reports whether machine accepts input in its entirety. The ^
// and $ anchors are satisfied at the start and end of input
// respectively.
func Match(machine *nfa.NFA, input string) bool {
	matched, _ := MatchContext(context.Background(), machine, input)
	return matched
}
func MatchContext(ctx context.Context, machine *nfa.NFA, input string) (bool, error) {
	if e := ctx.Err(); e != nil {
		return false, e
	}
	if machine == nil || machine.Start == nil {
		return false, nil
	}
	runes := []rune(input)
	current := epsilonClosureAt([]*nfa.State{machine.Start}, assertionsAt(runes, 0))
	for i, char := range runes {
		if e := ctx.Err(); e != nil {
			return false, e
		}
		current = epsilonClosureAt(Move(current, char), assertionsAt(runes, i+1))
		if len(current) == 0 {
			return false, nil
		}
	}
	return containsAcceptState(current, machine.Accept), ctx.Err()
}

// Search reports whether machine matches anywhere within input, unlike
// Match which requires the entire input to match. If a match is found,
// it also returns the [start, end) rune indices of the leftmost,
// longest such match. As with Match, ^ and $ are tied to the absolute
// start and end of input, not to where a candidate match begins.
func Search(machine *nfa.NFA, input string) (int, int, bool) {
	slots := SearchCaptures(machine, input, true)
	if slots == nil {
		return 0, 0, false
	}
	return slots[0], slots[1], true
}

// containsAcceptState reports whether accept appears in states.
func containsAcceptState(states []*nfa.State, accept *nfa.State) bool {
	for _, state := range states {
		if state == accept {
			return true
		}
	}

	return false
}
