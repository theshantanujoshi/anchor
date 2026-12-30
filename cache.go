package regex

import (
	"container/list"
	"context"
	"encoding/json"
	"fmt"
	"github.com/theshantanujoshi/anchor/nfa"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"
)

type CacheOptions struct {
	MaxEntries, MaxBytes int
	TTL                  time.Duration
}
type CacheStats struct {
	Entries, Bytes, InFlight int
	Hits, Misses             uint64
}
type cacheEntry struct {
	key     string
	pattern *Pattern
	cost    int
	created time.Time
}
type compileFlight struct {
	done    chan struct{}
	pattern *Pattern
	err     error
}
type CompileCache struct {
	mu                  sync.Mutex
	options             CacheOptions
	entries             map[string]*list.Element
	order               *list.List
	flights             map[string]*compileFlight
	bytes               int
	hits, misses, epoch uint64
}

func NewCompileCache(options CacheOptions) (*CompileCache, error) {
	if options.MaxEntries == 0 {
		options.MaxEntries = 32
	}
	if options.MaxBytes == 0 {
		options.MaxBytes = 8 << 20
	}
	if options.TTL == 0 {
		options.TTL = 5 * time.Minute
	}
	if options.MaxEntries < 1 || options.MaxEntries > 1024 || options.MaxBytes < 1 || options.MaxBytes > 128<<20 || options.TTL < 0 || options.TTL > time.Hour {
		return nil, &ExecutionError{Code: "invalid_cache_options"}
	}
	return &CompileCache{options: options, entries: map[string]*list.Element{}, order: list.New(), flights: map[string]*compileFlight{}}, nil
}
func (c *CompileCache) remove(e *list.Element) {
	entry := e.Value.(*cacheEntry)
	delete(c.entries, entry.key)
	c.bytes -= entry.cost
	c.order.Remove(e)
}
func (c *CompileCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.epoch++
	c.entries = map[string]*list.Element{}
	c.order.Init()
	c.bytes = 0
}
func (c *CompileCache) Stats() CacheStats {
	c.mu.Lock()
	defer c.mu.Unlock()
	return CacheStats{Entries: len(c.entries), Bytes: c.bytes, InFlight: len(c.flights), Hits: c.hits, Misses: c.misses}
}
func (c *CompileCache) Compile(ctx context.Context, source string, options CompileOptions) (*Pattern, error) {
	if ctx == nil {
		return nil, &ExecutionError{Code: "invalid_context"}
	}
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	if len(source) > 4096 {
		return Compile(source, options)
	}
	encoded, e := json.Marshal(options)
	if e != nil {
		return nil, e
	}
	key := fmt.Sprintf("%s/%p/%s/%s", runtime.Version(), options.JavaScriptRuntime, encoded, source)
	c.mu.Lock()
	if item := c.entries[key]; item != nil {
		entry := item.Value.(*cacheEntry)
		if time.Since(entry.created) < c.options.TTL {
			c.hits++
			c.order.MoveToFront(item)
			p := entry.pattern
			c.mu.Unlock()
			return p, nil
		}
		c.remove(item)
	}
	if flight := c.flights[key]; flight != nil {
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-flight.done:
			return flight.pattern, flight.err
		}
	}
	if len(c.flights) >= c.options.MaxEntries {
		c.mu.Unlock()
		return nil, &ExecutionError{Code: "cache_compile_queue_limit"}
	}
	flight := &compileFlight{done: make(chan struct{})}
	c.flights[key] = flight
	c.misses++
	epoch := c.epoch
	c.mu.Unlock()
	// Detach slices of large caller buffers before retaining source and names.
	source = strings.Clone(source)
	options.Parse.Flags = strings.Clone(options.Parse.Flags)
	options.Parse.Dialect = Dialect(strings.Clone(string(options.Parse.Dialect)))
	p, err := Compile(source, options)
	cost := 0
	if err == nil {
		cost = compiledCharge(p) + len(key) + 256
	}
	c.mu.Lock()
	flight.pattern, flight.err = p, err
	if err == nil && p.machine != nil && cost <= c.options.MaxBytes && epoch == c.epoch {
		for c.order.Len() > 0 && (c.order.Len() >= c.options.MaxEntries || c.bytes+cost > c.options.MaxBytes) {
			c.remove(c.order.Back())
		}
		entry := &cacheEntry{key: key, pattern: p, cost: cost, created: time.Now()}
		c.entries[key] = c.order.PushFront(entry)
		c.bytes += cost
	}
	delete(c.flights, key)
	close(flight.done)
	c.mu.Unlock()
	if e = ctx.Err(); e != nil {
		return nil, e
	}
	return p, err
}

// Charge retained public NFA structures conservatively; opaque native/standard
// executors are not retained because their compiled-memory size is unavailable.
func compiledCharge(p *Pattern) int {
	if p.machine == nil {
		return 0
	}
	cost := int(unsafe.Sizeof(*p)) + len(p.source) + len(p.parseOptions.Flags) + len(p.prefix)
	for name := range p.names {
		cost += len(name) + 64
	}
	seen := map[*nfa.State]bool{}
	stack := []*nfa.State{p.machine.Start}
	for len(stack) > 0 {
		s := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if s == nil || seen[s] {
			continue
		}
		seen[s] = true
		cost += int(unsafe.Sizeof(*s)) + cap(s.Transitions)*int(unsafe.Sizeof(nfa.Transition{})) + 64
		for _, tr := range s.Transitions {
			cost += cap(tr.Ranges) * int(unsafe.Sizeof(nfa.Range{}))
			stack = append(stack, tr.To)
		}
	}
	return cost
}
