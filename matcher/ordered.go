package matcher

import "github.com/theshantanujoshi/anchor/nfa"

// SearchFirst returns leftmost-first rune offsets using the shared single-pass executor.
func SearchFirst(machine *nfa.NFA, input string) (int, int, bool) {
	slots := SearchCaptures(machine, input, false)
	if slots == nil {
		return 0, 0, false
	}
	return slots[0], slots[1], true
}
