package matcher

import (
	"context"
	"github.com/theshantanujoshi/anchor/nfa"
)

func searchCapturesRestart(ctx context.Context, machine *nfa.NFA, input string, longest bool, from int) ([]int, error) {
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
