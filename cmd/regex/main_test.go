package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestCLIProcess(t *testing.T) {
	if os.Getenv("REGEX_CLI_TEST") == "1" {
		for i, arg := range os.Args {
			if arg == "--" {
				os.Args = append([]string{"github.com/theshantanujoshi/anchor"}, os.Args[i+1:]...)
				main()
				return
			}
		}
	}
	for _, tc := range []struct {
		args []string
		want string
		fail bool
	}{
		{[]string{"trace", "--dialect", "project-v1", "--format", "text", "a|ab", "ab"}, `Match (UTF-8 bytes)`, false},
		{[]string{"scan", "--dialect", "project-v1", "a"}, `"Column":2`, false},
		{[]string{"scan", "--dialect", "project-v1", "--format", "text", "a"}, `:1:2: bytes 2-3`, false},
		{[]string{"search", "--error-format", "json", "a"}, `"code":"missing_input"`, true},
		{[]string{"nonsense", "--error-format", "json", "a"}, `"code":"unknown_command"`, true},
		{[]string{"parse", "--error-format", "json", "--dialect", "project-v1", "é("}, `"span":`, true},
		{[]string{"search", "--error-format", "json", "--dialect", "project-v1", "--engine", "invalid", "a", "a"}, `"code":"invalid_engine"`, true},
		{[]string{"parse", "--json", "--dialect", "project-v1", "(?<x>a{2,3})"}, `anchor.ast/v1`, false},
		{[]string{"explain", "--dialect", "project-v1", "(a)\\1"}, `Backreference`, false},
		{[]string{"lint", "--dialect", "project-v1", "--fail-on", "warning", "(a+)+"}, `nested_repetition`, true},
		{[]string{"find-all", "--dialect", "project-v1", "a", "aba"}, `"start":2`, false},
		{[]string{"replace", "--dialect", "project-v1", "(a)", "a", "${1}!"}, `a!`, false},
		{[]string{"split", "--dialect", "project-v1", ",", "a,b"}, `["a","b"]`, false},
		{[]string{"translate", "--dialect", "project-v1", "a+"}, `go-1.26`, false},
		{[]string{"tokens", "--dialect", "go-1.26", "a"}, `unsupported_profile_tokens`, true},
		{[]string{"search", "--dialect", "project-v1", "--policy", "leftmost-first", "(?<=foo)bar", "foobar"}, `found: "bar"`, false},
		{[]string{"inspect", "--dialect", "project-v1", "(?<=a+)b"}, `unsupported_lookbehind_width`, false},
		{[]string{"search", "--dialect", "project-v1", "--policy", "leftmost-first", "(?<=a+)b", "ab"}, `unsupported_lookbehind_width`, true},
		{[]string{"search", "--dialect", "project-v1", "(?im)^abc$", "x\nABC\ny"}, `found: "ABC"`, false},
		{[]string{"search", "--dialect", "project-v1", "--engine", "advanced", "--policy", "leftmost-first", "(?im)^abc$", "x\nABC\ny"}, `found: "ABC"`, false},
		{[]string{"inspect", "--dialect", "project-v1", "(?i:a)(?-s)."}, `"flags"`, false},
		{[]string{"parse", "--dialect", "project-v1", "(?m-m)a"}, "invalid_flags", true},
		{[]string{"search", "--dialect", "project-v1", "--policy", "leftmost-first", "foo(?=bar)", "foobar"}, `found: "foo"`, false},
		{[]string{"match", "--dialect", "project-v1", "--policy", "leftmost-first", "a|ab", "ab"}, "match", false},
		{[]string{"search", "a|ab", "ab"}, `found: "ab"`, false},
		{[]string{"search", "--dialect", "project-v1", "--engine", "nfa", "--policy", "leftmost-first", "a(?=b)", "ab"}, "unsupported_feature", true},
		{[]string{"search", "--dialect", "project-v1", "a(?=b)", "ab"}, "lookahead requires advanced execution", true},
	} {
		cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestCLIProcess$", "--"}, tc.args...)...)
		cmd.Env = append(os.Environ(), "REGEX_CLI_TEST=1")
		if tc.args[0] == "scan" {
			cmd.Stdin = strings.NewReader("éa\r\n")
		}
		out, err := cmd.CombinedOutput()
		if (err != nil) != tc.fail || !strings.Contains(string(out), tc.want) {
			t.Fatalf("%v: %s %v", tc.args, out, err)
		}
	}
}
