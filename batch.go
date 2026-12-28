package regex

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"unicode/utf8"
)

type ScanOptions struct {
	MaxFileBytes                               int64
	MaxRecordBytes, MaxMatches, MaxOutputBytes int
}
type LocatedMatch struct {
	File         string
	Line, Column int
	Start, End   int64
	Captures     []Capture
}

func (p *Pattern) Scan(ctx context.Context, name string, reader io.Reader, options ScanOptions) ([]LocatedMatch, error) {
	if ctx == nil || reader == nil {
		return nil, &ExecutionError{Code: "invalid_scan_input"}
	}
	if options.MaxFileBytes == 0 {
		options.MaxFileBytes = 64 << 20
	}
	if options.MaxRecordBytes == 0 {
		options.MaxRecordBytes = 1 << 20
	}
	if options.MaxMatches == 0 {
		options.MaxMatches = 1000
	}
	if options.MaxOutputBytes == 0 {
		options.MaxOutputBytes = MaxResultBytes
	}
	if options.MaxFileBytes < 1 || options.MaxFileBytes > 1<<30 || options.MaxRecordBytes < 1 || options.MaxRecordBytes > 1<<20 || options.MaxMatches < 1 || options.MaxMatches > 10000 || options.MaxOutputBytes < 1 || options.MaxOutputBytes > MaxResultBytes {
		return nil, &ExecutionError{Code: "invalid_scan_limit"}
	}
	buffered := bufio.NewReaderSize(reader, 4096)
	var out []LocatedMatch
	offset := int64(0)
	line, used := 1, 0
	for {
		if e := ctx.Err(); e != nil {
			return out, e
		}
		record := []byte{}
		eof := false
		for {
			fragment, e := buffered.ReadSlice('\n')
			if len(record)+len(fragment) > options.MaxRecordBytes+2 {
				return out, &ExecutionError{Code: "record_limit"}
			}
			record = append(record, fragment...)
			if offset+int64(len(record)) > options.MaxFileBytes {
				return out, &ExecutionError{Code: "input_limit"}
			}
			if e == bufio.ErrBufferFull {
				continue
			}
			if e == io.EOF {
				eof = true
			} else if e != nil {
				return out, e
			}
			break
		}
		if len(record) == 0 && eof {
			return out, nil
		}
		length := len(record)
		text := record
		if len(text) > 0 && text[len(text)-1] == '\n' {
			text = text[:len(text)-1]
			if len(text) > 0 && text[len(text)-1] == '\r' {
				text = text[:len(text)-1]
			}
		}
		if len(text) > options.MaxRecordBytes {
			return out, &ExecutionError{Code: "record_limit"}
		}
		matches, e := p.FindAll(ctx, string(text), IterationOptions{MaxMatches: options.MaxMatches, MaxBytes: options.MaxOutputBytes})
		if e != nil {
			return out, e
		}
		for _, m := range matches {
			if len(out) >= options.MaxMatches {
				return out, &ExecutionError{Code: "match_limit"}
			}
			located := LocatedMatch{File: name, Line: line, Column: utf8.RuneCount(text[:m.Start]) + 1, Start: offset + int64(m.Start), End: offset + int64(m.End)}
			for _, c := range m.Captures {
				if c.Start >= 0 {
					c.Start += int(offset)
					c.End += int(offset)
				}
				located.Captures = append(located.Captures, c)
			}
			b, _ := json.Marshal(located)
			if used+len(b)+1 > options.MaxOutputBytes {
				return out, &ExecutionError{Code: "output_limit"}
			}
			used += len(b) + 1
			out = append(out, located)
		}
		offset += int64(length)
		line++
		if eof {
			return out, nil
		}
	}
}
