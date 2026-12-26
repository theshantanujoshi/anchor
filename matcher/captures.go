package matcher

import (
	"context"
	"github.com/theshantanujoshi/anchor/nfa"
)

type captureThread struct {
	state   *nfa.State
	slots   []int
	emit    bool
	history *historyLink
}

func captureClosure(seeds []captureThread, accept *nfa.State, pos int, ctx assertionContext) []captureThread {
	return captureClosureObserved(seeds, accept, pos, ctx, nil)
}
func captureClosureObserved(seeds []captureThread, accept *nfa.State, pos int, ctx assertionContext, o *observer) []captureThread {
	stack := make([]captureThread, 0, len(seeds))
	for i := len(seeds) - 1; i >= 0; i-- {
		stack = append(stack, seeds[i])
	}
	seen := map[*nfa.State]bool{}
	var result []captureThread
	for len(stack) > 0 {
		if !o.spend(0, 0, 1) {
			break
		}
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
			if o != nil && o.options.History && tag < 0 {
				if !o.spend(1, 32, 0) {
					break
				}
				t.history = &historyLink{event: CaptureEvent{Group: -tag, Start: t.slots[(-tag)*2], End: pos}, previous: t.history}
			}
		}
		if s == accept {
			stack = append(stack, captureThread{state: s, slots: t.slots, emit: true, history: t.history})
		}
		for i := len(s.Transitions) - 1; i >= 0; i-- {
			tr := s.Transitions[i]
			switch tr.Type {
			case nfa.TransitionBoundary, nfa.TransitionNonBoundary, nfa.TransitionEpsilon, nfa.TransitionStartAnchor, nfa.TransitionEndAnchor:
				if assertionAllows(tr, ctx) {
					stack = append(stack, captureThread{state: tr.To, slots: t.slots, history: t.history})
				}
			default:
				stack = append(stack, captureThread{state: s, slots: t.slots, emit: true, history: t.history})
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
