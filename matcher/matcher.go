package matcher

// Package matcher implements matching algorithms over NFAs. It exposes
// functionality to run an NFA against input and check for acceptance.

import "regex/nfa"

// EpsilonClosure returns the states reachable from states by taking zero or
// more epsilon transitions. Each reachable state appears at most once.
func EpsilonClosure(states []*nfa.State) []*nfa.State {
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
			if transition.Type != nfa.TransitionEpsilon || transition.To == nil || seen[transition.To] {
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
			matches := transition.Type == nfa.TransitionAny ||
				transition.Type == nfa.TransitionLiteral && transition.Value == input
			if !matches || transition.To == nil || seen[transition.To] {
				continue
			}

			seen[transition.To] = true
			next = append(next, transition.To)
		}
	}

	return next
}
