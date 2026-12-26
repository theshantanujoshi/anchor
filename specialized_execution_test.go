package regex

import "testing"

func TestSpecializedExecution(t *testing.T) {
	requireNativePCRE2(t)
	for _, tc := range []struct {
		p, s string
		want bool
	}{
		{"(a)?(?(1)b|c)", "ab", true}, {"(a)?(?(1)b|c)", "c", true},
		{"(?<p>a(?&p)?b)", "aaabbb", true},
		{"(?|(a)|(b))\\1", "bb", true},
		{"a\\Kb", "ab", true},
		{"\\X", "👩‍💻", true},
		{"(?<=a{1,2})b", "aab", false},
	} {
		p, e := Compile(tc.p, CompileOptions{Parse: Options{Dialect: PCRE2Native}, Policy: First})
		if e != nil {
			t.Fatal(tc.p, e)
		}
		got, e := p.Match(tc.s)
		if e != nil || got != tc.want {
			t.Fatalf("%+v %t %v", tc, got, e)
		}
	}
}
