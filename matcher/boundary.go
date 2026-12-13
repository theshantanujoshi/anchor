package matcher

func wordBoundary(input []rune, pos int) bool {
	word := func(r rune) bool {
		return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_'
	}
	left := pos > 0 && word(input[pos-1])
	right := pos < len(input) && word(input[pos])
	return left != right
}
