package matcher

import "regex/nfa"

// orderedClosure visits epsilon branches depth-first in compiler priority order.
// A state reached twice at the same input position keeps its first path.
func orderedClosure(seeds []*nfa.State, accept *nfa.State, pos, length int, boundary bool) []*nfa.State {
	type item struct {
		state *nfa.State
		emit  bool
	}
	stack := make([]item, 0, len(seeds))
	for i := len(seeds) - 1; i >= 0; i-- {
		stack = append(stack, item{state: seeds[i]})
	}
	seen := map[*nfa.State]bool{}
	var result []*nfa.State
	for len(stack) > 0 {
		entry := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		s := entry.state
		if entry.emit {
			result = append(result, s)
			continue
		}
		if s == nil || seen[s] {
			continue
		}
		seen[s] = true
		// Accept is lower priority than outgoing loop edges (notably Plus).
		if s == accept {
			stack = append(stack, item{state: s, emit: true})
		}
		for i := len(s.Transitions) - 1; i >= 0; i-- {
			tr := s.Transitions[i]
			switch tr.Type {
			case nfa.TransitionBoundary, nfa.TransitionNonBoundary:
				if (tr.Type == nfa.TransitionBoundary) == boundary {
					stack = append(stack, item{state: tr.To})
				}
			case nfa.TransitionEpsilon:
				stack = append(stack, item{state: tr.To})
			case nfa.TransitionStartAnchor:
				if pos == 0 {
					stack = append(stack, item{state: tr.To})
				}
			case nfa.TransitionEndAnchor:
				if pos == length {
					stack = append(stack, item{state: tr.To})
				}
			default:
				stack = append(stack, item{state: s, emit: true})
			}
		}
	}
	return result
}

// SearchFirst returns the leftmost match selected by ordered alternatives and
// greedy repetition. Offsets are runes, like Search. It does not backtrack.
func SearchFirst(machine *nfa.NFA, input string) (int, int, bool) {
	if machine == nil || machine.Start == nil {
		return 0, 0, false
	}
	runes := []rune(input)
	for start := 0; start <= len(runes); start++ {
		current := orderedClosure([]*nfa.State{machine.Start}, machine.Accept, start, len(runes), wordBoundary(runes, start))
		candidate := -1
		for pos := start; ; pos++ {
			for i, s := range current {
				if s == machine.Accept {
					candidate = pos
					current = current[:i]
					break
				}
			}
			if len(current) == 0 || pos == len(runes) {
				break
			}
			current = orderedClosure(Move(current, runes[pos]), machine.Accept, pos+1, len(runes), wordBoundary(runes, pos+1))
		}
		if candidate >= 0 {
			return start, candidate, true
		}
	}
	return 0, 0, false
}
