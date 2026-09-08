package main

// Command-line entrypoint for the regex engine: inspect lexer tokens
// and the parsed AST, or run full-string matching and substring
// search against compiled patterns.

import (
	"fmt"
	"os"

	"regex/ast"
	"regex/lexer" // Importing custom lexer package!
	"regex/matcher"
	"regex/nfa"
	"regex/parser"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	if command == "help" || command == "-h" || command == "--help" {
		printUsage()
		return
	}

	if len(os.Args) < 3 {
		printUsage()
		os.Exit(1)
	}

	pattern := os.Args[2]

	switch command {
	case "tokens":
		runTokens(pattern)

	case "parse":
		runParse(pattern)

	case "match":
		if len(os.Args) < 4 {
			printUsage()
			os.Exit(1)
		}

		runMatch(pattern, os.Args[3])

	case "search":
		if len(os.Args) < 4 {
			printUsage()
			os.Exit(1)
		}

		runSearch(pattern, os.Args[3])

	default:
		fmt.Printf("unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func runTokens(pattern string) {
	l := lexer.New(pattern)

	for {
		token := l.NextToken()

		fmt.Println(token)

		if token.Type == lexer.TokenEOF {
			break
		}
	}
}

func runParse(pattern string) {
	p := parser.New(pattern)

	node, err := p.Parse()

	if err != nil {
		fmt.Printf("Parse error: %v\n", err)
		os.Exit(1)
	}

	fmt.Print(ast.Print(node))
}

func runMatch(pattern, input string) {
	machine := compilePattern(pattern)

	if matcher.Match(machine, input) {
		fmt.Println("match")
	} else {
		fmt.Println("no match")
	}
}

func runSearch(pattern, input string) {
	machine := compilePattern(pattern)

	if start, end, found := matcher.Search(machine, input); found {
		runes := []rune(input)
		fmt.Printf("found: %q\n", string(runes[start:end]))
	} else {
		fmt.Println("no match")
	}
}

// compilePattern parses and compiles pattern into an NFA, or reports
// the error and exits. Shared by runMatch and runSearch.
func compilePattern(pattern string) *nfa.NFA {
	node, err := parser.New(pattern).Parse()

	if err != nil {
		fmt.Printf("Parse error: %v\n", err)
		os.Exit(1)
	}

	machine, err := nfa.Compile(node)

	if err != nil {
		fmt.Printf("Compile error: %v\n", err)
		os.Exit(1)
	}

	return machine
}

func printUsage() {
	fmt.Println("usage:")
	fmt.Println("  regex tokens <pattern>")
	fmt.Println("  regex parse <pattern>")
	fmt.Println("  regex match <pattern> <input>")
	fmt.Println("  regex search <pattern> <input>")
	fmt.Println("  regex help")
	fmt.Println()
	fmt.Println("pattern syntax:")
	fmt.Println("  literals, . * + ? | ( )")
	fmt.Println("  character classes: [abc] [a-z] [^abc]")
	fmt.Println(`  shorthand classes: \d \D \w \W \s \S`)
	fmt.Println("  anchors: ^ $")
	fmt.Println(`  escaped metacharacters: \* \. etc.`)
}
