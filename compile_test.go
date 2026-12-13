package regex

import "testing"

func TestFullMatchingAlternatives(t *testing.T) {
	for _, policy := range []MatchPolicy{First, Longest} {
		p, err := Compile("a|ab", CompileOptions{Policy: policy})
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			input string
			want  bool
		}{{"ab", true}, {"a", true}, {"abc", false}, {"", false}} {
			got, err := p.Match(tc.input)
			if err != nil || got != tc.want {
				t.Fatalf("%s %q: %v %v", policy, tc.input, got, err)
			}
		}
	}
	p, err := Compile("a(?=b)b", CompileOptions{Policy: First})
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := p.Match("ab"); err != nil || !ok {
		t.Fatalf("%v %v", ok, err)
	}
}

func TestHybridRouting(t *testing.T) {
	for _, tc := range []struct {
		pattern, input, want string
		policy               MatchPolicy
		backend              EngineMode
	}{
		{"a|ab", "ab", "ab", Longest, NFA}, {"a|ab", "ab", "a", First, NFA},
		{"foo(?=bar)", "foobar", "foo", First, Advanced},
		{"foo(?!bar)", "foobaz", "foo", First, Advanced},
		{"界(?=x)", "é界x", "界", First, Advanced},
		{`\s`, "\v", "\v", First, NFA}, {".", "\n", "\n", First, NFA},
	} {
		p, e := Compile(tc.pattern, CompileOptions{Policy: tc.policy})
		if e != nil {
			t.Fatalf("%s: %v", tc.pattern, e)
		}
		if p.Backend() != tc.backend {
			t.Fatal(p.Backend())
		}
		m, e := p.Search(tc.input)
		if e != nil || m == nil {
			t.Fatalf("%s: %+v %v", tc.pattern, m, e)
		}
		if tc.input[m.Start:m.End] != tc.want {
			t.Fatalf("%s: %+v", tc.pattern, m)
		}
	}
	for _, pattern := range []string{`\d`, `a$`} {
		p, e := Compile(pattern, CompileOptions{Policy: First})
		if e != nil {
			t.Fatal(e)
		}
		input := "٣"
		if pattern == "a$" {
			input = "a\n"
		}
		if m, e := p.Search(input); m != nil || e != nil {
			t.Fatalf("semantic drift: %+v %v", m, e)
		}
	}
	for _, o := range []CompileOptions{{Engine: Advanced, Policy: Longest}, {Policy: "unknown"}} {
		if _, e := Compile("a", o); e == nil {
			t.Fatal("invalid route accepted")
		}
	}
	if _, e := Compile("a(?=b)", CompileOptions{}); e == nil {
		t.Fatal("lookahead routed to longest NFA")
	}
}
