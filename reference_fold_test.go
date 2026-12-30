package regex

import (
	"context"
	"testing"
)

func TestReferenceFold(t *testing.T) {
	requireNativePCRE2(t)
	for _, tc := range []struct {
		p, s          string
		unicode, want bool
	}{
		{`(?i)(a)\1`, "aA", false, true}, {`(?i)(k)\1`, "kK", false, false}, {`(?i)(é)\1`, "éÉ", false, false},
		{`(?i)(k)\1`, "kK", true, true}, {`(?i)(é)\1`, "éÉ", true, true}, {`(?i)(ß)\1`, "ßSS", true, false},
		{`(?i)(a)?b\1`, "b", false, false}, {`(?i)(a*)\1`, "", false, true}, {`(?i)(?<x>a+)\k<x>`, "aaAA", false, true},
		{`(?i)(?=(a))a\1`, "aA", false, true}, {`(?i)(a)+\1`, "aaA", false, true},
		{`(?i:(a))(?-i:\1)`, "aA", false, false}, {`(?-i:(a))(?i:\1)`, "aA", false, true},
		{`(?i)([^a])\1`, "bB", false, true}, {`(?i)([^a])\1`, "aA", false, false},
		{`(?i)(s)\1`, "sſ", false, false}, {`(?i)(s)\1`, "sſ", true, true},
		{`(?i)(𐐀)\1`, "𐐀𐐨", true, true},
	} {
		p, e := Compile(tc.p, CompileOptions{Parse: Options{UnicodeFold: tc.unicode}, Policy: First})
		if e != nil {
			t.Fatal(e)
		}
		got, e := p.MatchContext(context.Background(), tc.s)
		if e != nil || got != tc.want {
			t.Fatalf("%+v got %t %v lowered %s", tc, got, e, p.nativePattern)
		}
	}
}
