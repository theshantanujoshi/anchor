package matcher

import (
	"context"
	"regex/nfa"
)

type captureThread struct {
	state *nfa.State
	slots []int
	emit  bool
}

func captureClosure(seeds []captureThread, accept *nfa.State, pos int, ctx assertionContext) []captureThread {
	stack := make([]captureThread, 0, len(seeds))
	for i := len(seeds) - 1; i >= 0; i-- {
		stack = append(stack, seeds[i])
	}
	seen := map[*nfa.State]bool{}
	var result []captureThread
	for len(stack) > 0 {
		t := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		s := t.state
		if t.emit {
			result = append(result, t)
			continue
		}
		if s == nil || seen[s] {
			continue
		}
		seen[s] = true
		if tag := s.Capture; tag != 0 {
			t.slots = append([]int(nil), t.slots...)
			index := tag * 2
			if tag < 0 {
				index = (-tag)*2 + 1
			}
			t.slots[index] = pos
		}
		if s == accept {
			stack = append(stack, captureThread{s, t.slots, true})
		}
		for i := len(s.Transitions) - 1; i >= 0; i-- {
			tr := s.Transitions[i]
			switch tr.Type {
			case nfa.TransitionBoundary, nfa.TransitionNonBoundary, nfa.TransitionEpsilon, nfa.TransitionStartAnchor, nfa.TransitionEndAnchor:
				if assertionAllows(tr, ctx) {
					stack = append(stack, captureThread{tr.To, t.slots, false})
				}
			default:
				stack = append(stack, captureThread{s, t.slots, true})
			}
		}
	}
	return result
}

// SearchCaptures returns rune start/end pairs, including group zero. Unmatched
// groups use -1,-1. Longest ties retain the highest-priority capture path.
func SearchCaptures(machine *nfa.NFA, input string, longest bool) []int {
	result, _ := SearchCapturesFrom(context.Background(), machine, input, longest, 0)
	return result
}
func SearchCapturesFrom(ctx context.Context, machine *nfa.NFA, input string, longest bool, from int) ([]int, error) {
	if machine == nil || machine.Start == nil {
		return nil, nil
	}
	runes := []rune(input)
	for start := from; start <= len(runes); start++ {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		slots := make([]int, 2*(machine.Groups+1))
		for i := range slots {
			slots[i] = -1
		}
		slots[0] = start
		current := captureClosure([]captureThread{{state: machine.Start, slots: slots}}, machine.Accept, start, assertionsAt(runes, start))
		var candidate []int
		for pos := start; ; pos++ {
			if e := ctx.Err(); e != nil {
				return nil, e
			}
			for i, t := range current {
				if t.state == machine.Accept {
					candidate = append([]int(nil), t.slots...)
					candidate[1] = pos
					if !longest {
						current = current[:i]
					}
					break
				}
			}
			if len(current) == 0 || pos == len(runes) {
				break
			}
			var next []captureThread
			for _, t := range current {
				for _, tr := range t.state.Transitions {
					if transitionMatches(tr, runes[pos]) {
						next = append(next, captureThread{state: tr.To, slots: t.slots})
					}
				}
			}
			current = captureClosure(next, machine.Accept, pos+1, assertionsAt(runes, pos+1))
		}
		if candidate != nil {
			return candidate, nil
		}
	}
	return nil, nil
}
