package regex

import (
	"context"
	"errors"
	"github.com/theshantanujoshi/anchor/matcher"
	"unicode/utf8"
)

type ObservationOptions = matcher.ObservationOptions
type CaptureEvent = matcher.CaptureEvent
type TraceThread = matcher.TraceThread
type TraceFrame = matcher.TraceFrame
type ObservedMatch struct {
	Match   *Match
	History []CaptureEvent
	Frames  []TraceFrame
}

func (p *Pattern) Observe(ctx context.Context, input string, options ObservationOptions) (ObservedMatch, error) {
	if p.machine == nil {
		return ObservedMatch{}, &ExecutionError{Code: "unsupported_backend_observation"}
	}
	if ctx == nil {
		return ObservedMatch{}, &ExecutionError{Code: "invalid_context"}
	}
	if len(input) > 1<<20 {
		return ObservedMatch{}, &ExecutionError{Code: "input_limit"}
	}
	if !utf8.ValidString(input) {
		return ObservedMatch{}, &ExecutionError{Code: "invalid_utf8"}
	}
	result, e := matcher.SearchObserved(ctx, p.machine, input, p.policy == Longest, options)
	if e != nil {
		if errors.Is(e, context.Canceled) || errors.Is(e, context.DeadlineExceeded) {
			return ObservedMatch{}, e
		}
		return ObservedMatch{}, &ExecutionError{Code: e.Error()}
	}
	positions := []int{}
	for offset := range input {
		positions = append(positions, offset)
	}
	positions = append(positions, len(input))
	mapSlot := func(s int) int {
		if s < 0 {
			return s
		}
		return positions[s]
	}
	for i, v := range result.Slots {
		result.Slots[i] = mapSlot(v)
	}
	for i, event := range result.History {
		result.History[i].Start = mapSlot(event.Start)
		result.History[i].End = mapSlot(event.End)
	}
	for i, frame := range result.Frames {
		result.Frames[i].Position = mapSlot(frame.Position)
		for j, thread := range frame.Threads {
			for k, v := range thread.Captures {
				result.Frames[i].Threads[j].Captures[k] = mapSlot(v)
			}
		}
	}
	return ObservedMatch{Match: indexMatch(result.Slots), History: result.History, Frames: result.Frames}, nil
}
