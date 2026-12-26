package matcher

import (
	"context"
	"fmt"
	"github.com/theshantanujoshi/anchor/nfa"
)

type CaptureEvent struct{ Group, Start, End int }
type TraceThread struct {
	State    int
	Priority int
	Captures []int
}
type TraceFrame struct {
	Position int
	Threads  []TraceThread
}
type ObservationOptions struct {
	MaxEvents, MaxBytes, MaxWork int
	History, Trace               bool
}
type Observation struct {
	Slots   []int
	History []CaptureEvent
	Frames  []TraceFrame
}
type historyLink struct {
	event    CaptureEvent
	previous *historyLink
}
type observer struct {
	options             ObservationOptions
	events, bytes, work int
	err                 error
	chosen              *historyLink
	frames              []TraceFrame
}

func (o *observer) spend(events, bytes, work int) bool {
	if o == nil {
		return true
	}
	o.events += events
	o.bytes += bytes
	o.work += work
	if o.events > o.options.MaxEvents {
		o.err = fmt.Errorf("event_limit")
	}
	if o.bytes > o.options.MaxBytes {
		o.err = fmt.Errorf("output_limit")
	}
	if o.work > o.options.MaxWork {
		o.err = fmt.Errorf("work_limit")
	}
	return o.err == nil
}
func SearchObserved(ctx context.Context, machine *nfa.NFA, input string, longest bool, options ObservationOptions) (Observation, error) {
	if options.MaxEvents == 0 {
		options.MaxEvents = 10000
	}
	if options.MaxBytes == 0 {
		options.MaxBytes = 4 << 20
	}
	if options.MaxWork == 0 {
		options.MaxWork = 1000000
	}
	if options.MaxEvents < 1 || options.MaxEvents > 100000 || options.MaxBytes < 1 || options.MaxBytes > 4<<20 || options.MaxWork < 1 || options.MaxWork > 10000000 {
		return Observation{}, fmt.Errorf("invalid_observation_limit")
	}
	o := &observer{options: options}
	slots, e := searchObserved(ctx, machine, input, longest, 0, o)
	if e != nil {
		return Observation{}, e
	}
	result := Observation{Slots: slots, Frames: o.frames}
	for event := o.chosen; event != nil; event = event.previous {
		result.History = append(result.History, event.event)
	}
	for i, j := 0, len(result.History)-1; i < j; i, j = i+1, j-1 {
		result.History[i], result.History[j] = result.History[j], result.History[i]
	}
	return result, nil
}
