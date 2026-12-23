package regex

import (
	"reflect"
	"regexp"
	"testing"
	"unicode/utf8"

	"github.com/theshantanujoshi/anchor/matcher"
	"github.com/theshantanujoshi/anchor/nfa"
)

func TestMultilineFlagAnchorConformance(t *testing.T) {
	patterns := []string{
		`(?m)^`, `(?m)$`, `(?m)^$`, `(?m)^(a*)$`, `(?m)^a+$`,
		`(?m)^a|b$`, `(?m)\Aa$`, `(?m)^a\z`, `(?m)\A(a*)\z`,
		`(?m:^a$)|^b$`, `(?m)^(?-m:a$)`, `(?m)^a$(?-m)$`,
		`(?im-s)^(a.+)$`, `(?m)^\b(a+)\b$`, `(?m)^\B$`, `(?m)(^)(a?)($)`,
		`(?m)(?s:^.$)`, `(?m-s)^.+$`, `(?m-s)^(.+?)$`, `(?m)^界$`,
	}
	inputs := []string{"", "a", "A", "aa", "ab", "b", "\n", "\n\n", "a\n", "\na", "\na\n", "b\na\nb", "a\r\n", "\r", "é\naa\n界", "界\n", "界", "AA\nb"}
	for _, pattern := range patterns {
		checkFlagReference(t, pattern, inputs)
	}
}

func TestMultilineLowerLevelAndLongest(t *testing.T) {
	for _, pattern := range []string{`(?m)^a|aa$`, `(?m)^a+$`, `(?m)^$`, `(?m)\A.*\z`, `(?m)^界$`} {
		node, err := Parse(pattern, Options{})
		if err != nil {
			t.Fatal(err)
		}
		machine, err := nfa.Compile(node)
		if err != nil {
			t.Fatal(err)
		}
		p, err := Compile(pattern, CompileOptions{Policy: Longest})
		if err != nil {
			t.Fatal(err)
		}
		first := regexp.MustCompile(`(?s)` + pattern)
		longest := regexp.MustCompile(`(?s)` + pattern)
		longest.Longest()
		for _, input := range []string{"", "\n", "aa\naa", "é\n界\n", "x\na\nx", "a\r\n", "\r\na\n"} {
			start, end, ok := matcher.SearchFirst(machine, input)
			assertRuneMatch(t, input, start, end, ok, first.FindStringIndex(input))
			start, end, ok = matcher.Search(machine, input)
			assertRuneMatch(t, input, start, end, ok, longest.FindStringIndex(input))
			got, err := p.Search(input)
			if err != nil {
				t.Fatal(err)
			}
			var spans []int
			if got != nil {
				for _, c := range got.Captures {
					spans = append(spans, c.Start, c.End)
				}
			}
			if !reflect.DeepEqual(spans, longest.FindStringSubmatchIndex(input)) {
				t.Fatalf("%s %q: %v", pattern, input, spans)
			}
		}
	}
}

func assertRuneMatch(t *testing.T, input string, start, end int, ok bool, want []int) {
	t.Helper()
	if ok != (want != nil) {
		t.Fatalf("%q: match %t vs %v", input, ok, want)
	}
	if ok && (start != utf8.RuneCountInString(input[:want[0]]) || end != utf8.RuneCountInString(input[:want[1]])) {
		t.Fatalf("%q: %d:%d vs bytes %v", input, start, end, want)
	}
}

func TestMultilineLookaheadAndAbsoluteEnd(t *testing.T) {
	p, err := Compile(`(?im)^(?<word>a+)(?=$)`, CompileOptions{Policy: First})
	if err != nil {
		t.Fatal(err)
	}
	m, err := p.Search("é\nAA\n")
	if err != nil || m == nil || m.Start != 3 || m.End != 5 || m.Captures[1].Start != 3 {
		t.Fatalf("%+v %v", m, err)
	}
	for _, pattern := range []string{`a$`, `a\z`, `(?m)a\z`, `(?m:a)(?-m)$`} {
		for _, mode := range []EngineMode{NFA, Advanced} {
			p, err := Compile(pattern, CompileOptions{Engine: mode, Policy: First})
			if err != nil {
				t.Fatal(err)
			}
			m, err := p.Search("a\n")
			if err != nil || m != nil {
				t.Fatalf("%s %s unexpectedly matched final LF: %+v %v", mode, pattern, m, err)
			}
		}
	}
}
