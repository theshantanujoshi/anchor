package lsp

import "fmt"

type Position struct{ Line, Character int }
type Range struct{ Start, End Position }

func ByteOffset(source string, p Position) (int, error) {
	if p.Line < 0 || p.Character < 0 {
		return 0, fmt.Errorf("invalid_position")
	}
	line, units := 0, 0
	for offset, r := range source {
		if line == p.Line && units == p.Character {
			return offset, nil
		}
		if r == '\n' {
			if line == p.Line {
				return 0, fmt.Errorf("invalid_position")
			}
			line++
			units = 0
			continue
		}
		if line == p.Line {
			units++
			if r > 0xffff {
				units++
			}
			if units > p.Character {
				return 0, fmt.Errorf("unrepresentable_utf16_position")
			}
		}
	}
	if line == p.Line && units == p.Character {
		return len(source), nil
	}
	return 0, fmt.Errorf("invalid_position")
}
func positionAt(source string, offset int) map[string]int {
	line, units := 0, 0
	for i, r := range source {
		if i >= offset {
			break
		}
		if r == '\n' {
			line++
			units = 0
		} else {
			units++
			if r > 0xffff {
				units++
			}
		}
	}
	return map[string]int{"line": line, "character": units}
}
func spanRange(source string, start, end int) map[string]any {
	if start < 0 || start > len(source) {
		start = 0
	}
	if end < start || end > len(source) {
		end = start
	}
	return map[string]any{"start": positionAt(source, start), "end": positionAt(source, end)}
}
