// Package playground serves an offline, loopback-only regex workbench. The
// request bridge supports regular project and Go engines only.
package playground

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	regex "github.com/theshantanujoshi/anchor"
	"github.com/theshantanujoshi/anchor/explain"
	"net"
	"net/http"
	"strings"
	"time"
)

//go:embed index.html
var page string

//go:embed app.js
var script string

//go:embed style.css
var style string

type Server struct {
	token string
	busy  chan struct{}
}

func NewHandler() (http.Handler, error) {
	token := make([]byte, 32)
	if _, e := rand.Read(token); e != nil {
		return nil, e
	}
	return &Server{token: hex.EncodeToString(token), busy: make(chan struct{}, 2)}, nil
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	host := r.Host
	if h, _, e := net.SplitHostPort(host); e == nil {
		host = h
	}
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		http.Error(w, "loopback host required", http.StatusForbidden)
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'none'")
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Path == "/api/run" {
		s.run(w, r)
		return
	}
	if r.Method != "GET" {
		http.Error(w, "method not allowed", 405)
		return
	}
	switch r.URL.Path {
	case "/":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, strings.ReplaceAll(page, "ANCHOR_CSRF_TOKEN", s.token))
	case "/app.js":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		fmt.Fprint(w, script)
	case "/style.css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		fmt.Fprint(w, style)
	default:
		http.NotFound(w, r)
	}
}
func (s *Server) run(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	if r.Header.Get("X-Anchor-Token") != s.token {
		http.Error(w, "invalid token", 403)
		return
	}
	if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+r.Host {
		http.Error(w, "origin forbidden", 403)
		return
	}
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		http.Error(w, "JSON required", 415)
		return
	}
	select {
	case s.busy <- struct{}{}:
		defer func() { <-s.busy }()
	default:
		http.Error(w, "busy", 429)
		return
	}
	var request struct {
		Pattern, Input, Dialect, Policy string
		Trace                           bool
	}
	r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if e := decoder.Decode(&request); e != nil {
		http.Error(w, "invalid request", 400)
		return
	}
	if len(request.Pattern) > 4096 || len(request.Input) > 64<<10 {
		http.Error(w, "input limit", 413)
		return
	}
	dialect := regex.Dialect(request.Dialect)
	if dialect == "" {
		dialect = regex.Project
	}
	if dialect != regex.Project && dialect != regex.Go {
		http.Error(w, "regular profiles only", 400)
		return
	}
	mode := regex.NFA
	if dialect == regex.Go {
		mode = regex.Auto
	}
	policy := regex.MatchPolicy(request.Policy)
	if policy == "" {
		policy = regex.First
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	options := regex.CompileOptions{Parse: regex.Options{Dialect: dialect}, Engine: mode, Policy: policy, EnableOptimizations: true}
	p, e := regex.Compile(request.Pattern, options)
	response := map[string]any{"offsets": "UTF-8 bytes", "profile": dialect, "policy": policy}
	if e != nil {
		response["error"] = regex.DescribeError(e)
	} else {
		matches, err := p.FindAll(ctx, request.Input, regex.IterationOptions{MaxMatches: 100, MaxBytes: 1 << 20})
		if err != nil {
			response["error"] = regex.DescribeError(err)
		} else {
			response["matches"] = matches
		}
		response["backend"] = p.Backend()
		response["names"] = p.GroupNames()
		if explanation, err := explain.Describe(request.Pattern, options.Parse); err == nil {
			response["explanation"] = explanation.Text()
			response["capabilities"] = explanation.Capabilities
		}
		if request.Trace {
			observation, err := p.Observe(ctx, request.Input, regex.ObservationOptions{Trace: true, History: true, MaxEvents: 2000, MaxBytes: 256 << 10, MaxWork: 200000})
			if err != nil {
				response["trace_error"] = regex.DescribeError(err)
			} else {
				response["trace"] = observation
			}
		}
	}
	data, e := json.Marshal(response)
	if e != nil || len(data) > 1<<20 {
		http.Error(w, "output limit", 413)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}
