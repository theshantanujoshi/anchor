package matcher

import "github.com/theshantanujoshi/anchor/nfa"

type assertionContext struct {
	start, end, lineStart, lineEnd, boundary, hasInput bool
}

func assertionsAt(input []rune, pos int) assertionContext {
	return assertionContext{
		start: pos == 0, end: pos == len(input),
		lineStart: pos == 0 || input[pos-1] == '\n',
		lineEnd:   pos == len(input) || input[pos] == '\n',
		boundary:  wordBoundary(input, pos), hasInput: true,
	}
}

func assertionAllows(tr nfa.Transition, ctx assertionContext) bool {
	switch tr.Type {
	case nfa.TransitionEpsilon:
		return true
	case nfa.TransitionStartAnchor:
		return ctx.start || (tr.Multiline && ctx.lineStart)
	case nfa.TransitionEndAnchor:
		return ctx.end || (tr.Multiline && ctx.lineEnd)
	case nfa.TransitionBoundary:
		return ctx.hasInput && ctx.boundary
	case nfa.TransitionNonBoundary:
		return ctx.hasInput && !ctx.boundary
	default:
		return false
	}
}
