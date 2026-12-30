package main

// Command-line entrypoint for the regex engine: inspect lexer tokens
// and the parsed AST, or run full-string matching and substring
// search against compiled patterns.

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/theshantanujoshi/anchor"
	"github.com/theshantanujoshi/anchor/analysis"
	"github.com/theshantanujoshi/anchor/ast"
	"github.com/theshantanujoshi/anchor/compat"
	"github.com/theshantanujoshi/anchor/explain"
	"github.com/theshantanujoshi/anchor/lexer" // Importing custom lexer package!
	"github.com/theshantanujoshi/anchor/lint"
	"github.com/theshantanujoshi/anchor/parser"
)

var version = "dev"
var commit = "unknown"

func main() {
	for i, arg := range os.Args[1:] {
		if arg == "--error-format=json" {
			errorFormat = "json"
		}
		if arg == "--error-format" && i+2 < len(os.Args) {
			errorFormat = os.Args[i+2]
		}
	}
	defer recoverCommand()

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	if command == "version" {
		fmt.Printf("Anchor %s (%s)\n", version, commit)
		return
	}

	if command == "help" || command == "-h" || command == "--help" {
		printUsage()
		return
	}

	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&errorFormat, "error-format", errorFormat, "text or json diagnostics")
	jsonOutput := flags.Bool("json", false, "structured output")
	failOn := flags.String("fail-on", "error", "lint exit threshold: error or warning")
	maxMatches := flags.Int("max-matches", 1000, "maximum emitted matches")
	outputFormat := flags.String("format", "jsonl", "scan output: jsonl or text")
	templateDialect := flags.String("template-dialect", "anchor-braced-v1", "replacement dialect")
	maxParts := flags.Int("max-parts", 1000, "maximum total split fields")
	includeCaptures := flags.Bool("include-captures", false, "include delimiter captures in split fields")
	target := flags.String("target", "go-1.26", "translation target profile")
	dialectFlags := flags.String("flags", "", "external profile flags")
	dialect := flags.String("dialect", string(parser.Baseline), "baseline-v1 or project-v1")
	engineMode := flags.String("engine", "auto", "auto, nfa, or advanced")
	policy := flags.String("policy", "leftmost-longest", "leftmost-longest or leftmost-first")
	timeout := flags.Duration("timeout", 100*time.Millisecond, "approximate advanced execution timeout")
	if e := flags.Parse(os.Args[2:]); e != nil {
		panic(commandFailure{e, 2})
	}
	if errorFormat != "text" && errorFormat != "json" {
		fatal(fmt.Errorf("invalid_error_format"))
	}
	args := flags.Args()
	if len(args) < 1 {
		fatal(&regex.ExecutionError{Code: "missing_pattern"})
	}
	options := parser.Options{Dialect: parser.Dialect(*dialect), Flags: *dialectFlags}
	if options.Dialect != parser.Baseline && options.Dialect != parser.Project && options.Dialect != parser.Go && options.Dialect != parser.ECMAScript && options.Dialect != parser.PCRE2 && options.Dialect != parser.PCRE2Native {
		fatal(&regex.Diagnostic{Code: "unsupported_profile", Message: *dialect})
	}
	pattern := args[0]
	execution := regex.CompileOptions{Parse: options, Engine: regex.EngineMode(*engineMode), Policy: regex.MatchPolicy(*policy), Timeout: *timeout}

	switch command {
	case "scan":
		runFiles(pattern, args[1:], execution, *maxMatches, *outputFormat)
	case "trace":
		if len(args) < 2 {
			fatal(fmt.Errorf("input required"))
		}
		p := compilePattern(pattern, execution)
		observed, e := p.Observe(context.Background(), args[1], regex.ObservationOptions{Trace: true, History: true})
		if e != nil {
			fatal(e)
		}
		if *outputFormat == "text" {
			description, err := explain.Describe(pattern, options)
			if err != nil {
				fatal(err)
			}
			var text strings.Builder
			text.WriteString(description.Text())
			fmt.Fprintf(&text, "Match (UTF-8 bytes): %+v\n", observed.Match)
			for _, frame := range observed.Frames {
				fmt.Fprintf(&text, "Byte %d: %+v\n", frame.Position, frame.Threads)
				if text.Len() > regex.MaxResultBytes {
					fatal(&regex.ExecutionError{Code: "output_limit"})
				}
			}
			fmt.Print(text.String())
			return
		}
		if e = json.NewEncoder(os.Stdout).Encode(observed); e != nil {
			fatal(e)
		}
	case "compat", "translate":
		var result any
		var e error
		if command == "compat" {
			result, e = compat.Check(pattern, options, parser.Dialect(*target))
		} else {
			result, e = compat.Translate(pattern, options, parser.Dialect(*target))
		}
		if e != nil {
			fatal(e)
		}
		if e = json.NewEncoder(os.Stdout).Encode(result); e != nil {
			fatal(e)
		}
	case "split":
		if len(args) < 2 {
			fatal(fmt.Errorf("input required"))
		}
		p := compilePattern(pattern, execution)
		out, e := p.Split(context.Background(), args[1], regex.SplitOptions{MaxParts: *maxParts, IncludeCaptures: *includeCaptures, Iteration: regex.IterationOptions{MaxMatches: *maxMatches}})
		if e != nil {
			fatal(e)
		}
		if e = json.NewEncoder(os.Stdout).Encode(out); e != nil {
			fatal(e)
		}
	case "replace":
		if len(args) < 3 {
			fatal(fmt.Errorf("input and replacement required"))
		}
		p := compilePattern(pattern, execution)
		out, e := p.Replace(context.Background(), args[1], args[2], regex.ReplaceOptions{Dialect: regex.TemplateDialect(*templateDialect), Iteration: regex.IterationOptions{MaxMatches: *maxMatches}})
		if e != nil {
			fatal(e)
		}
		fmt.Println(out)
	case "find-all":
		if len(args) < 2 {
			fatal(fmt.Errorf("input required"))
		}
		p := compilePattern(pattern, execution)
		matches, e := p.FindAll(context.Background(), args[1], regex.IterationOptions{MaxMatches: *maxMatches})
		if e != nil {
			fatal(e)
		}
		if e = json.NewEncoder(os.Stdout).Encode(matches); e != nil {
			fatal(e)
		}
	case "lint":
		if *failOn != "error" && *failOn != "warning" {
			fatal(fmt.Errorf("invalid lint threshold"))
		}
		findings, e := lint.Check(pattern, options)
		if e != nil {
			fatal(e)
		}
		if e = json.NewEncoder(os.Stdout).Encode(findings); e != nil {
			fatal(e)
		}
		for _, f := range findings {
			if f.Severity == "error" || (*failOn == "warning" && f.Severity == "warning") {
				os.Exit(1)
			}
		}
	case "explain":
		e, err := explain.Describe(pattern, options)
		if err != nil {
			fatal(err)
		}
		if *jsonOutput {
			if err = json.NewEncoder(os.Stdout).Encode(e); err != nil {
				fatal(err)
			}
		} else {
			fmt.Print(e.Text())
		}
	case "inspect":
		report, err := analysis.Analyze(pattern, options)
		if err != nil {
			fatal(err)
		}
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(report); err != nil {
			fatal(err)
		}
	case "tokens":
		runTokens(pattern, options)

	case "parse":
		if *jsonOutput {
			d, e := parser.ParseDocument(pattern, options)
			if e != nil {
				fatal(e)
			}
			b, e := d.JSON()
			if e != nil {
				fatal(e)
			}
			fmt.Println(string(b))
		} else {
			runParse(pattern, options)
		}

	case "match":
		if len(args) < 2 {
			fatal(&regex.ExecutionError{Code: "missing_input"})
		}

		runMatch(pattern, args[1], execution)

	case "search":
		if len(args) < 2 {
			fatal(&regex.ExecutionError{Code: "missing_input"})
		}

		runSearch(pattern, args[1], execution)

	default:
		fatal(&regex.ExecutionError{Code: "unknown_command"})
	}
}

func runTokens(pattern string, options parser.Options) {
	if options.Dialect != parser.Project && options.Dialect != parser.Baseline {
		fatal(fmt.Errorf("unsupported_profile_tokens"))
	}
	l := lexer.New(pattern)
	if options.Dialect == parser.Project {
		l = lexer.NewStrict(pattern)
	}

	for {
		token := l.NextToken()

		if token.Type == lexer.TokenInvalid {
			fatal(&regex.Diagnostic{Code: "invalid_syntax", Start: token.Start, End: token.End, Message: token.Error})
		}
		fmt.Println(token)

		if token.Type == lexer.TokenEOF {
			break
		}
	}
}

func runParse(pattern string, options parser.Options) {
	node, err := parser.Parse(pattern, options)

	if err != nil {
		fatal(err)
	}

	fmt.Print(ast.Print(node))
}

func runMatch(pattern, input string, options regex.CompileOptions) {
	compiled := compilePattern(pattern, options)
	ok, err := compiled.Match(input)
	if err != nil {
		fatal(err)
	}
	if ok {
		fmt.Println("match")
	} else {
		fmt.Println("no match")
	}
}

func runSearch(pattern, input string, options regex.CompileOptions) {
	compiled := compilePattern(pattern, options)
	match, err := compiled.Search(input)
	if err != nil {
		fatal(err)
	}
	if match != nil {
		fmt.Printf("found: %q\n", input[match.Start:match.End])
	} else {
		fmt.Println("no match")
	}
}

func compilePattern(pattern string, options regex.CompileOptions) *regex.Pattern {
	compiled, err := regex.Compile(pattern, options)
	if err != nil {
		fatal(err)
	}
	return compiled
}

func printUsage() {
	fmt.Println("Anchor commands: version, tokens, parse [--json], inspect, explain [--json], lint, match, search, find-all, replace, split, compat, translate")
	fmt.Println("profiles: baseline-v1, project-v1, go-1.26, ecmascript-2025, pcre2-10.49 (parse-only)")
	fmt.Println("external flags: --flags imsu; Go backend: go-standard; ECMAScript backend: javascript")
	fmt.Println("usage (optional --dialect baseline-v1|project-v1 before pattern):")
	fmt.Println("  regex tokens <pattern>")
	fmt.Println("  regex parse <pattern>")
	fmt.Println("  regex inspect [--dialect project-v1] <pattern>")
	fmt.Println("  regex match <pattern> <input>")
	fmt.Println("  regex search <pattern> <input>")
	fmt.Println("  regex help")
	fmt.Println("  matching options: --engine auto|nfa|advanced --policy leftmost-longest|leftmost-first --timeout 100ms")
	fmt.Println()
	fmt.Println("pattern syntax:")
	fmt.Println("  literals, . * + ? | ( )")
	fmt.Println("  character classes: [abc] [a-z] [^abc]")
	fmt.Println(`  shorthand classes: \d \D \w \W \s \S`)
	fmt.Println("  anchors: ^ $")
	fmt.Println(`  escaped metacharacters: \* \. etc.`)
}

func fatal(e error) { panic(commandFailure{e, 1}) }
