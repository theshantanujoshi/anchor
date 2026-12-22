// Package engine contains execution adapters. It does not select pattern dialects.
package engine

import (
	"fmt"
	"github.com/dlclark/regexp2"
	"strings"
	"time"
	"unicode/utf8"
)

type Error struct{ Code string }

func (e *Error) Error() string { return e.Code }

type Capture struct {
	Start int `json:"start"`
	End   int `json:"end"`
}
type Match struct {
	Start    int       `json:"start"`
	End      int       `json:"end"`
	Captures []Capture `json:"captures"`
}

// Advanced is immutable after construction and safe for concurrent searches.
// Only certified, backend-native patterns may enter this internal adapter.
type Advanced struct{ expression *regexp2.Regexp }

// CompileAdvanced uses leftmost-first semantics. Timeout is approximate: the
// dependency checks a coarse clock internally. It is not a hard deadline.
func CompileAdvanced(pattern string, timeout time.Duration) (*Advanced, error) {
	if timeout <= 0 || timeout > time.Second {
		return nil, &Error{Code: "invalid_timeout"}
	}
	if len(pattern) > 4096 {
		return nil, &Error{Code: "pattern_limit"}
	}
	if !utf8.ValidString(pattern) {
		return nil, &Error{Code: "invalid_utf8"}
	}
	re, err := regexp2.Compile(pattern, 0)
	if err != nil {
		return nil, fmt.Errorf("advanced compile: %w", err)
	}
	re.MatchTimeout = timeout
	return &Advanced{expression: re}, nil
}

func (a *Advanced) Search(input string) (*Match, error) {
	return a.SearchFrom(input, 0)
}
func (a *Advanced) SearchFrom(input string, startByte int) (*Match, error) {
	if len(input) > 1<<20 {
		return nil, &Error{Code: "input_limit"}
	}
	if !utf8.ValidString(input) {
		return nil, &Error{Code: "invalid_utf8"}
	}
	if startByte < 0 || startByte > len(input) || (startByte < len(input) && !utf8.RuneStart(input[startByte])) {
		return nil, &Error{Code: "invalid_offset"}
	}
	m, err := a.expression.FindRunesMatchStartingAt([]rune(input), utf8.RuneCountInString(input[:startByte]))
	if err != nil {
		// The pinned backend embeds the entire input in timeout errors. Never
		// expose that error or assume other backend errors mean no match.
		if strings.HasPrefix(err.Error(), "match timeout after ") {
			return nil, &Error{Code: "execution_limit"}
		}
		return nil, &Error{Code: "backend_failure"}
	}
	if m == nil {
		return nil, nil
	}
	start, end := len(input), len(input)
	runeIndex := 0
	for offset := range input {
		if runeIndex == m.Index {
			start = offset
		}
		if runeIndex == m.Index+m.Length {
			end = offset
			break
		}
		runeIndex++
	}
	offsets := make([]int, 0, len(input)+1)
	for offset := range input {
		offsets = append(offsets, offset)
	}
	offsets = append(offsets, len(input))
	result := &Match{Start: start, End: end}
	for _, g := range m.Groups() {
		c := Capture{Start: -1, End: -1}
		if len(g.Captures) > 0 {
			c.Start = offsets[g.Index]
			c.End = offsets[g.Index+g.Length]
		}
		result.Captures = append(result.Captures, c)
	}
	return result, nil
}
