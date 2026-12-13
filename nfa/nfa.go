package nfa

// Package nfa provides simple non-deterministic finite automaton
// (NFA) construction primitives used by the regex compiler.

type TransitionType int

const (
	TransitionEpsilon TransitionType = iota
	TransitionLiteral
	TransitionAny
	TransitionCharClass
	TransitionStartAnchor
	TransitionEndAnchor
	TransitionBoundary
	TransitionNonBoundary
)

type State struct {
	Capture     int // Signed group index: positive opens, negative closes.
	ID          int
	Transitions []Transition
}

// Range represents an inclusive range of runes matched by a
// TransitionCharClass transition. A single rune is Lo == Hi.
type Range struct {
	Lo rune
	Hi rune
}

type Transition struct {
	Multiline bool // LF line boundaries for start/end assertion transitions.
	Type      TransitionType
	Value     rune
	Ranges    []Range
	Negated   bool
	To        *State
}

type NFA struct {
	Groups int
	Start  *State
	Accept *State
}

type Builder struct {
	nextID int
}

func NewBuilder() *Builder {
	return &Builder{}
}

func (b *Builder) NewState() *State {
	state := &State{
		ID: b.nextID,
	}

	b.nextID++

	return state
}

// AddEpsilon adds an epsilon (empty) transition from `from` to `to`.
func AddEpsilon(from, to *State) {
	from.Transitions = append(
		from.Transitions,
		Transition{
			Type: TransitionEpsilon,
			To:   to,
		},
	)
}

// AddEplipson is kept as a compatibility alias for older call sites.
func AddEplipson(from, to *State) {
	AddEpsilon(from, to)
}

// AddLiteral adds a transition that consumes the given rune value.
func AddLiteral(from, to *State, value rune) {
	from.Transitions = append(
		from.Transitions,
		Transition{
			Type:  TransitionLiteral,
			Value: value,
			To:    to,
		},
	)
}

// AddAny adds a transition that matches any single rune.
func AddAny(from, to *State) {
	from.Transitions = append(
		from.Transitions,
		Transition{
			Type: TransitionAny,
			To:   to,
		},
	)
}

// AddCharClass adds a transition that matches any rune contained in
// one of the given ranges. If negated is true, it instead matches any
// rune not contained in one of the given ranges.
func AddCharClass(from, to *State, ranges []Range, negated bool) {
	from.Transitions = append(
		from.Transitions,
		Transition{
			Type:    TransitionCharClass,
			Ranges:  ranges,
			Negated: negated,
			To:      to,
		},
	)
}

// AddStartAnchor adds a zero-width transition that is only followable
// at the start of the input, representing the ^ assertion.
func AddStartAnchor(from, to *State) {
	from.Transitions = append(
		from.Transitions,
		Transition{
			Type: TransitionStartAnchor,
			To:   to,
		},
	)
}

// AddEndAnchor adds a zero-width transition that is only followable
// at the end of the input, representing the $ assertion.
func AddEndAnchor(from, to *State) {
	from.Transitions = append(
		from.Transitions,
		Transition{
			Type: TransitionEndAnchor,
			To:   to,
		},
	)
}
