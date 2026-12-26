package matcher

import (
	"context"
	"github.com/theshantanujoshi/anchor/nfa"
)

// SearchCapturesFrom carries ordered starts in one pass. At a shared state and
// input position, the earliest/highest-priority thread dominates future work.
// Captures cost O(groups) per copied tag; this is not a DFA complexity claim.
func SearchCapturesFrom(ctx context.Context, machine *nfa.NFA, input string, longest bool, from int) ([]int, error) {
	return searchObserved(ctx, machine, input, longest, from, nil)
}
func searchObserved(ctx context.Context, machine *nfa.NFA, input string, longest bool, from int, o *observer) ([]int, error) {
	if machine == nil || machine.Start == nil {
		return nil, nil
	}
	runes := []rune(input)
	if from < 0 || from > len(runes) {
		return nil, nil
	}
	var seeds []captureThread
	var candidate []int
	for pos := from; pos <= len(runes); pos++ {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		if candidate == nil {
			slots := make([]int, 2*(machine.Groups+1))
			for i := range slots {
				slots[i] = -1
			}
			slots[0] = pos
			seeds = append(seeds, captureThread{state: machine.Start, slots: slots})
		}
		current := captureClosureObserved(seeds, machine.Accept, pos, assertionsAt(runes, pos), o)
		if o != nil {
			if o.err != nil {
				return nil, o.err
			}
			if o.options.Trace {
				if !o.spend(1, 32, 0) {
					return nil, o.err
				}
				frame := TraceFrame{Position: pos}
				for priority, t := range current {
					if !o.spend(1, 24+8*len(t.slots), 1) {
						return nil, o.err
					}
					frame.Threads = append(frame.Threads, TraceThread{State: t.state.ID, Priority: priority, Captures: append([]int(nil), t.slots...)})
				}
				o.frames = append(o.frames, frame)
			}
		}
		for i, t := range current {
			if t.state == machine.Accept {
				if candidate == nil || t.slots[0] <= candidate[0] {
					candidate = append([]int(nil), t.slots...)
					candidate[1] = pos
					if o != nil {
						o.chosen = t.history
					}
				}
				if !longest {
					current = current[:i]
				}
				break
			}
		}
		if candidate != nil && longest {
			keep := current[:0]
			for _, t := range current {
				if t.slots[0] <= candidate[0] {
					keep = append(keep, t)
				}
			}
			current = keep
		}
		if pos == len(runes) || (candidate != nil && len(current) == 0) {
			return candidate, nil
		}
		seeds = nil
		for _, t := range current {
			for _, tr := range t.state.Transitions {
				if transitionMatches(tr, runes[pos]) {
					seeds = append(seeds, captureThread{state: tr.To, slots: t.slots, history: t.history})
				}
			}
		}
	}
	return candidate, nil
}
