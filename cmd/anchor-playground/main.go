package main

import (
	"flag"
	"fmt"
	"github.com/theshantanujoshi/anchor/internal/playground"
	"net"
	"net/http"
	"os"
	"time"
)

var version = "dev"
var commit = "unknown"

func main() {
	showVersion := flag.Bool("version", false, "show version without serving")
	addr := flag.String("addr", "127.0.0.1:8080", "loopback listen address")
	flag.Parse()
	if *showVersion {
		fmt.Printf("Anchor playground %s (%s)\n", version, commit)
		return
	}
	host, _, e := net.SplitHostPort(*addr)
	if e != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
		fmt.Fprintln(os.Stderr, "explicit loopback IP required")
		os.Exit(1)
	}
	handler, e := playground.NewHandler()
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	listener, e := net.Listen("tcp", *addr)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	fmt.Println("Anchor playground: http://" + listener.Addr().String())
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	if e = server.Serve(listener); e != nil && e != http.ErrServerClosed {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
