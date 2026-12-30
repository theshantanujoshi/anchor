package replacement

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Span struct{ Start, End int }

func Render(dialect, template, input string, captures []Span, names map[string]int, maxBytes int) (string, error) {
	if dialect != "go-expand-v1" && dialect != "ecmascript-replace-v1" {
		return "", fmt.Errorf("unsupported_template_dialect")
	}
	if maxBytes < 1 || maxBytes > 4<<20 || len(template) > 4<<20 {
		return "", fmt.Errorf("template_limit")
	}
	if len(captures) == 0 || captures[0].Start < 0 {
		return "", fmt.Errorf("invalid_capture")
	}
	for _, c := range captures {
		if c.Start == -1 && c.End == -1 {
			continue
		}
		if c.Start < 0 || c.End < c.Start || c.End > len(input) {
			return "", fmt.Errorf("invalid_capture")
		}
	}
	var out strings.Builder
	write := func(s string) error {
		if out.Len()+len(s) > maxBytes {
			return fmt.Errorf("output_limit")
		}
		out.WriteString(s)
		return nil
	}
	capture := func(index int) string {
		if index < 0 || index >= len(captures) || captures[index].Start < 0 {
			return ""
		}
		return input[captures[index].Start:captures[index].End]
	}
	for i := 0; i < len(template); {
		if template[i] != '$' {
			end := strings.IndexByte(template[i:], '$')
			if end < 0 {
				end = len(template) - i
			}
			if e := write(template[i : i+end]); e != nil {
				return "", e
			}
			i += end
			continue
		}
		if i+1 >= len(template) {
			if e := write("$"); e != nil {
				return "", e
			}
			break
		}
		next := template[i+1]
		if next == '$' {
			if e := write("$"); e != nil {
				return "", e
			}
			i += 2
			continue
		}
		if dialect == "go-expand-v1" {
			start, end := i+1, i+1
			braced := next == '{'
			if braced {
				start++
				end = start
			}
			for end < len(template) {
				r, size := utf8.DecodeRuneInString(template[end:])
				if r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
					break
				}
				end += size
			}
			if end == start || (braced && (end == len(template) || template[end] != '}')) {
				if e := write("$"); e != nil {
					return "", e
				}
				i++
				continue
			}
			key := template[start:end]
			index, e := strconv.Atoi(key)
			if e != nil || (len(key) > 1 && key[0] == '0') {
				var ok bool
				index, ok = names[key]
				if !ok {
					index = -1
				}
			}
			if e = write(capture(index)); e != nil {
				return "", e
			}
			i = end
			if braced {
				i++
			}
			continue
		}
		value := ""
		consumed := 2
		valid := true
		switch next {
		case '&':
			value = capture(0)
		case 96:
			value = input[:captures[0].Start]
		case '\'':
			value = input[captures[0].End:]
		case '<':
			end := strings.IndexByte(template[i+2:], '>')
			if end < 0 || len(names) == 0 {
				valid = false
			} else {
				key := template[i+2 : i+2+end]
				index, ok := names[key]
				if ok {
					value = capture(index)
				}
				consumed = end + 3
			}
		default:
			if next >= '0' && next <= '9' {
				index := int(next - '0')
				if i+2 < len(template) && template[i+2] >= '0' && template[i+2] <= '9' {
					two := index*10 + int(template[i+2]-'0')
					if two > 0 && two < len(captures) {
						index = two
						consumed = 3
					}
				}
				if index == 0 || index >= len(captures) {
					valid = false
				} else {
					value = capture(index)
				}
			} else {
				valid = false
			}
		}
		if !valid {
			value = "$"
			consumed = 1
		}
		if e := write(value); e != nil {
			return "", e
		}
		i += consumed
	}
	return out.String(), nil
}
