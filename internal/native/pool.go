package native

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"
)

type PoolOptions struct {
	Workers, Queue, CacheEntries, MaxRequests int
	Lifetime                                  time.Duration
}
type Pool struct {
	options PoolOptions
	tokens  chan struct{}
	idle    chan *processWorker
	closed  chan struct{}
	wake    chan struct{}
	mu      sync.Mutex
	count   int
	once    sync.Once
	seq     atomic.Uint64
}
type processWorker struct {
	cmd      *exec.Cmd
	in       io.WriteCloser
	out      *bufio.Scanner
	born     time.Time
	requests int
	once     sync.Once
}

func NewPool(o PoolOptions) (*Pool, error) {
	if o.Workers == 0 {
		o.Workers = 2
	}
	if o.Queue == 0 {
		o.Queue = 8
	}
	if o.MaxRequests == 0 {
		o.MaxRequests = 1000
	}
	if o.Lifetime == 0 {
		o.Lifetime = 5 * time.Minute
	}
	if o.CacheEntries == 0 {
		o.CacheEntries = 32
	}
	if o.Workers < 1 || o.Workers > 8 || o.Queue < 0 || o.Queue > 64 || o.MaxRequests < 1 || o.MaxRequests > 10000 || o.CacheEntries < 0 || o.CacheEntries > 128 || o.Lifetime <= 0 || o.Lifetime > time.Hour {
		return nil, &Error{Code: "invalid_pool_options"}
	}
	return &Pool{options: o, tokens: make(chan struct{}, o.Workers+o.Queue), idle: make(chan *processWorker, o.Workers), closed: make(chan struct{}), wake: make(chan struct{}, o.Workers)}, nil
}
func (w *processWorker) stop() {
	w.once.Do(func() { w.in.Close(); w.cmd.Process.Kill(); w.cmd.Wait() })
}
func (p *Pool) signal() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}
func (p *Pool) discard(w *processWorker) {
	w.stop()
	p.mu.Lock()
	p.count--
	p.mu.Unlock()
	p.signal()
}
func (p *Pool) start() (*processWorker, error) {
	cmd := exec.Command("node", "--max-old-space-size=96", "-e", worker)
	cmd.Env = append(os.Environ(), "ANCHOR_WORKER_PROTOCOL=jsonl", fmt.Sprintf("ANCHOR_WORKER_CACHE=%d", p.options.CacheEntries))
	in, e := cmd.StdinPipe()
	if e != nil {
		return nil, e
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		in.Close()
		return nil, e
	}
	if e = cmd.Start(); e != nil {
		in.Close()
		return nil, &Error{Code: "node_unavailable"}
	}
	scan := bufio.NewScanner(out)
	scan.Buffer(make([]byte, 4096), 4<<20)
	return &processWorker{cmd: cmd, in: in, out: scan, born: time.Now()}, nil
}
func (p *Pool) acquire(ctx context.Context) (*processWorker, error) {
	var pending *processWorker
	for {
		if pending != nil {
			w := pending
			pending = nil
			if time.Since(w.born) > p.options.Lifetime || w.requests >= p.options.MaxRequests {
				p.discard(w)
				continue
			}
			return w, nil
		}
		select {
		case <-p.closed:
			return nil, &Error{Code: "native_pool_closed"}
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		select {
		case w := <-p.idle:
			pending = w
			continue
		default:
		}
		p.mu.Lock()
		if p.count < p.options.Workers {
			p.count++
			p.mu.Unlock()
			w, e := p.start()
			if e != nil {
				p.mu.Lock()
				p.count--
				p.mu.Unlock()
				p.signal()
			}
			return w, e
		}
		p.mu.Unlock()
		select {
		case <-p.wake:
			continue
		case w := <-p.idle:
			pending = w
			continue
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-p.closed:
			return nil, &Error{Code: "native_pool_closed"}
		}
	}
}
func (p *Pool) Call(ctx context.Context, q Request, timeout time.Duration) (Response, error) {
	if ctx == nil {
		return Response{}, &Error{Code: "invalid_context"}
	}
	if timeout <= 0 || timeout > time.Second {
		return Response{}, &Error{Code: "invalid_timeout"}
	}
	if q.Runtime != "" || len(q.Pattern) > 4096 || len(q.Input) > 1<<20 || len(q.Units) > 1<<20 {
		return Response{}, &Error{Code: "native_input_limit"}
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	select {
	case <-ctx.Done():
		return Response{}, ctx.Err()
	default:
	}
	select {
	case p.tokens <- struct{}{}:
		defer func() { <-p.tokens }()
	default:
		return Response{}, &Error{Code: "native_queue_limit"}
	}
	w, e := p.acquire(ctx)
	if e != nil {
		return Response{}, e
	}
	id := p.seq.Add(1)
	payload, e := json.Marshal(q)
	if e != nil {
		p.discard(w)
		return Response{}, e
	}
	frame := []byte(fmt.Sprintf("{\"id\":%d,\"request\":", id))
	frame = append(frame, payload...)
	frame = append(frame, '}', '\n')
	type result struct {
		response Response
		err      error
	}
	done := make(chan result, 1)
	go func() {
		if _, e := w.in.Write(frame); e != nil {
			done <- result{err: e}
			return
		}
		if !w.out.Scan() {
			done <- result{err: &Error{Code: "native_protocol"}}
			return
		}
		var reply struct {
			ID       uint64
			Response Response
		}
		if e := json.Unmarshal(w.out.Bytes(), &reply); e != nil || reply.ID != id {
			done <- result{err: &Error{Code: "native_protocol"}}
			return
		}
		done <- result{response: reply.Response}
	}()
	select {
	case <-ctx.Done():
		p.discard(w)
		return Response{}, ctx.Err()
	case <-p.closed:
		p.discard(w)
		return Response{}, &Error{Code: "native_pool_closed"}
	case r := <-done:
		if r.err != nil {
			p.discard(w)
			return Response{}, r.err
		}
		w.requests++
		p.mu.Lock()
		select {
		case <-p.closed:
			p.mu.Unlock()
			p.discard(w)
		default:
			p.idle <- w
			p.mu.Unlock()
		}
		if r.response.Error != "" {
			return r.response, &Error{Code: r.response.Error}
		}
		return r.response, nil
	}
}
func (p *Pool) Close() error {
	p.once.Do(func() {
		p.mu.Lock()
		close(p.closed)
		for {
			select {
			case w := <-p.idle:
				w.stop()
				p.count--
			default:
				p.mu.Unlock()
				return
			}
		}
	})
	return nil
}
