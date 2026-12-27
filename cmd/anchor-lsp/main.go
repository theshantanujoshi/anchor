package main

import (
	"context"
	"fmt"
	"github.com/theshantanujoshi/anchor/internal/lsp"
	"os"
)

func main() {
	if e := lsp.Serve(context.Background(), os.Stdin, os.Stdout); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
