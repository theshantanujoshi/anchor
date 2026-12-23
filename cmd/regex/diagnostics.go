package main

import (
	"fmt"
	"os"
	"github.com/theshantanujoshi/anchor"
)

type commandFailure struct {
	err      error
	exitCode int
}

var errorFormat = "text"

func recoverCommand() {
	if p := recover(); p != nil {
		failure, ok := p.(commandFailure)
		if !ok {
			panic(p)
		}
		if errorFormat == "json" {
			fmt.Fprintln(os.Stderr, string(regex.DescribeError(failure.err).JSON()))
		} else {
			fmt.Fprintln(os.Stderr, failure.err)
		}
		os.Exit(failure.exitCode)
	}
}
