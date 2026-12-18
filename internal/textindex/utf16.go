package textindex

import "unicode/utf8"

// UTF16Offsets maps UTF-16 boundaries to UTF-8 byte offsets. -1 marks the
// unrepresentable boundary inside a supplementary scalar's surrogate pair.
func UTF16Offsets(s string) []int {
	out := []int{0}
	for offset, r := range s {
		size := utf8.RuneLen(r)
		if r > 0xffff {
			out = append(out, -1)
		}
		out = append(out, offset+size)
	}
	return out
}
func ByteToUTF16(s string, offset int) (int, bool) {
	for i, b := range UTF16Offsets(s) {
		if b == offset {
			return i, true
		}
	}
	return 0, false
}
