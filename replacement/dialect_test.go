package replacement

import "testing"

func TestECMAScriptLeadingZeroCapture(t *testing.T) {
	got, err := Render("ecmascript-replace-v1", "$01|$00|$09|$1|$0", "a", []Span{{0, 1}, {0, 1}}, nil, 100)
	if err != nil || got != "a|$00|$09|a|$0" {
		t.Fatalf("%q %v", got, err)
	}
}

func TestUnmatchedWholeCaptureRejected(t *testing.T) {
	for _, template := range []string{"$`", "$'", "$&"} {
		if _, err := Render("ecmascript-replace-v1", template, "a", []Span{{-1, -1}}, nil, 100); err == nil {
			t.Fatal("unmatched whole capture accepted")
		}
	}
}
