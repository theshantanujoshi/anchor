package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/theshantanujoshi/anchor"
	"os"
	"os/signal"
)

func runFiles(pattern string, paths []string, options regex.CompileOptions, limit int) {
	if len(paths) == 0 {
		paths = []string{"-"}
	}
	if len(paths) > 128 {
		fatal(fmt.Errorf("file_count_limit"))
	}
	p := compilePattern(pattern, options)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	used, count := 0, 0
	for _, name := range paths {
		file := os.Stdin
		closeFile := false
		if name != "-" {
			info, e := os.Lstat(name)
			if e != nil {
				fatal(e)
			}
			if !info.Mode().IsRegular() {
				fatal(fmt.Errorf("unsupported_file_type"))
			}
			file, e = os.Open(name)
			if e != nil {
				fatal(e)
			}
			closeFile = true
		}
		matches, e := p.Scan(ctx, name, file, regex.ScanOptions{MaxMatches: limit, MaxOutputBytes: regex.MaxResultBytes - used})
		if closeFile {
			file.Close()
		}
		if e != nil {
			fatal(e)
		}
		for _, match := range matches {
			if count >= limit {
				fatal(fmt.Errorf("match_limit"))
			}
			b, e := json.Marshal(match)
			if e != nil {
				fatal(e)
			}
			if used+len(b)+1 > regex.MaxResultBytes {
				fatal(fmt.Errorf("output_limit"))
			}
			used += len(b) + 1
			count++
			fmt.Println(string(b))
		}
	}
}
