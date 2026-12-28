package regex

import (
	"context"
	"fmt"
	"github.com/theshantanujoshi/anchor/replacement"
	"strconv"
	"strings"
	"unicode/utf8"
)

type TemplateDialect string

const GoTemplate TemplateDialect = "go-expand-v1"
const ECMAScriptTemplate TemplateDialect = "ecmascript-replace-v1"

const (
	BracedTemplate  TemplateDialect = "anchor-braced-v1"
	LiteralTemplate TemplateDialect = "literal-v1"
)

type ReplaceOptions struct {
	Dialect   TemplateDialect
	First     bool
	MaxBytes  int
	Iteration IterationOptions
}
type replacementPart struct {
	literal   string
	capture   int
	isCapture bool
}

func (p *Pattern) replacement(template string, dialect TemplateDialect) ([]replacementPart, error) {
	if !utf8.ValidString(template) {
		return nil, &ExecutionError{Code: "invalid_utf8"}
	}
	if len(template) > MaxResultBytes {
		return nil, &ExecutionError{Code: "template_limit"}
	}
	if dialect == LiteralTemplate {
		return []replacementPart{{literal: template}}, nil
	}
	if dialect != BracedTemplate {
		return nil, &ExecutionError{Code: "unsupported_template_dialect"}
	}
	count := 0
	if p.machine != nil {
		count = p.machine.Groups
	} else if p.goRE != nil {
		count = p.goRE.NumSubexp()
	} else {
		count = p.captureCount
	}
	parts := []replacementPart{}
	for len(template) > 0 {
		i := strings.IndexByte(template, '$')
		if i < 0 {
			parts = append(parts, replacementPart{literal: template})
			break
		}
		if i > 0 {
			parts = append(parts, replacementPart{literal: template[:i]})
		}
		template = template[i+1:]
		if strings.HasPrefix(template, "$") {
			parts = append(parts, replacementPart{literal: "$"})
			template = template[1:]
			continue
		}
		if !strings.HasPrefix(template, "{") {
			return nil, &ExecutionError{Code: "invalid_replacement_template"}
		}
		end := strings.IndexByte(template, '}')
		if end < 0 {
			return nil, &ExecutionError{Code: "invalid_replacement_template"}
		}
		key := template[1:end]
		numeric := key != ""
		for _, r := range key {
			if r < '0' || r > '9' {
				numeric = false
			}
		}
		index, e := strconv.Atoi(key)
		if !numeric {
			e = fmt.Errorf("named capture")
		}
		if e != nil {
			var ok bool
			index, ok = p.names[key]
			if !ok {
				return nil, &ExecutionError{Code: "unknown_replacement_capture"}
			}
		}
		if key == "" || index < 0 || index > count {
			return nil, &ExecutionError{Code: "unknown_replacement_capture"}
		}
		parts = append(parts, replacementPart{capture: index, isCapture: true})
		template = template[end+1:]
	}
	return parts, nil
}
func (p *Pattern) Replace(ctx context.Context, input, template string, options ReplaceOptions) (string, error) {
	if options.Dialect == GoTemplate || options.Dialect == ECMAScriptTemplate {
		if !utf8.ValidString(template) {
			return "", &ExecutionError{Code: "invalid_utf8"}
		}
		if len(template) > MaxResultBytes {
			return "", &ExecutionError{Code: "template_limit"}
		}
		return p.ReplaceFunc(ctx, input, func(m *Match) (string, error) {
			spans := make([]replacement.Span, len(m.Captures))
			for i, c := range m.Captures {
				spans[i] = replacement.Span{Start: c.Start, End: c.End}
			}
			limit := options.MaxBytes
			if limit == 0 {
				limit = MaxResultBytes
			}
			s, e := replacement.Render(string(options.Dialect), template, input, spans, p.names, limit)
			if e != nil {
				return "", &ExecutionError{Code: e.Error()}
			}
			return s, nil
		}, options)
	}

	parts, e := p.replacement(template, options.Dialect)
	if e != nil {
		return "", e
	}
	return p.ReplaceFunc(ctx, input, func(m *Match) (string, error) {
		var b strings.Builder
		for _, part := range parts {
			if !part.isCapture {
				b.WriteString(part.literal)
			} else {
				c := m.Captures[part.capture]
				if c.Start >= 0 {
					b.WriteString(input[c.Start:c.End])
				}
			}
			if b.Len() > MaxResultBytes {
				return "", &ExecutionError{Code: "output_limit"}
			}
		}
		return b.String(), nil
	}, options)
}
func (p *Pattern) ReplaceFunc(ctx context.Context, input string, fn func(*Match) (string, error), options ReplaceOptions) (string, error) {
	if fn == nil {
		return "", &ExecutionError{Code: "invalid_callback"}
	}
	limit := options.MaxBytes
	if limit == 0 {
		limit = MaxResultBytes
	}
	if limit < 0 || limit > MaxResultBytes {
		return "", &ExecutionError{Code: "invalid_output_limit"}
	}
	it, e := p.Iterator(ctx, input, options.Iteration)
	if e != nil {
		return "", e
	}
	var b strings.Builder
	cursor := 0
	appendText := func(s string) error {
		if b.Len()+len(s) > limit {
			return &ExecutionError{Code: "output_limit"}
		}
		b.WriteString(s)
		return nil
	}
	for {
		m, e := it.Next()
		if e != nil {
			return "", e
		}
		if m == nil {
			break
		}
		if e = appendText(input[cursor:m.Start]); e != nil {
			return "", e
		}
		end := m.End
		value, e := fn(m)
		if e != nil {
			return "", e
		}
		if !utf8.ValidString(value) {
			return "", &ExecutionError{Code: "invalid_utf8"}
		}
		if e = ctx.Err(); e != nil {
			return "", e
		}
		if e = appendText(value); e != nil {
			return "", e
		}
		cursor = end
		if options.First {
			break
		}
	}
	if e = appendText(input[cursor:]); e != nil {
		return "", e
	}
	return b.String(), nil
}
