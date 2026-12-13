package parser

import (
	"fmt"
	"strconv"
	"strings"
)

func repetitionBounds(raw string) (int, int, error) {
	parts := strings.Split(raw, ",")
	bad := fmt.Errorf("expected {n}, {n,}, or {n,m}, with bounds at most 1000")
	if len(parts) > 2 {
		return 0, 0, bad
	}
	parse := func(s string) (int, error) {
		if s == "" {
			return 0, bad
		}
		for _, ch := range s {
			if ch < '0' || ch > '9' {
				return 0, bad
			}
		}
		n, err := strconv.Atoi(s)
		if err != nil || n > 1000 {
			return 0, bad
		}
		return n, nil
	}
	min, err := parse(parts[0])
	if err != nil {
		return 0, 0, err
	}
	if len(parts) == 1 {
		return min, min, nil
	}
	if parts[1] == "" {
		return min, -1, nil
	}
	max, err := parse(parts[1])
	if err != nil || max < min {
		return 0, 0, bad
	}
	return min, max, nil
}
