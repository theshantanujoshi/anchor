package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/theshantanujoshi/anchor/internal/lsp"
	"os"
)

var version = "dev"
var commit = "unknown"

func main() {
	showVersion := flag.Bool("version", false, "show version without starting server")
	flag.Parse()
	if *showVersion {
		fmt.Printf("Anchor LSP %s (%s)\n", version, commit)
		return
	}
	if e := lsp.Serve(context.Background(), os.Stdin, os.Stdout); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
