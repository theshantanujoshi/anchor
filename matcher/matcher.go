package matcher

// Package matcher implements matching algorithms over NFAs. It exposes
// functionality to run an NFA against input and check for acceptance.

import "regex/nfa"

// EpsilonClosure returns the states reachable from states by taking zero or
// more epsilon transitions. Each reachable state appears at most once.
func EpsilonClosure(states []*nfa.State) []*nfa.State {
	return epsilonClosureAt(states, false, false)
}

// epsilonClosureAt returns the states reachable from states by taking
// zero or more epsilon transitions, additionally following
// TransitionStartAnchor when atStart is true and TransitionEndAnchor
// when atEnd is true. This lets ^ and $ act as zero-width assertions
// tied to the matcher's current position in the input.
func epsilonClosureAt(states []*nfa.State, atStart, atEnd bool) []*nfa.State {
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
			followable := transition.Type == nfa.TransitionEpsilon ||
				(transition.Type == nfa.TransitionStartAnchor && atStart) ||
				(transition.Type == nfa.TransitionEndAnchor && atEnd)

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
	if machine == nil || machine.Start == nil {
		return false
	}

	runes := []rune(input)

	current := epsilonClosureAt([]*nfa.State{machine.Start}, true, len(runes) == 0)

	for i, char := range runes {
		current = epsilonClosureAt(Move(current, char), false, i == len(runes)-1)
		if len(current) == 0 {
			return false
		}
	}

	for _, state := range current {
		if state == machine.Accept {
			return true
		}
	}

	return false
}
