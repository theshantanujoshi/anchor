package parser

import "fmt"

// Diagnostic identifies a syntax failure in the original pattern's byte offsets.
type Diagnostic struct {
	Code       string
	Start, End int
	Message    string
}

func (d *Diagnostic) Error() string {
	return fmt.Sprintf("%s at bytes [%d,%d): %s", d.Code, d.Start, d.End, d.Message)
}

func (p *Parser) diagnostic(code, message string) error {
	return &Diagnostic{Code: code, Start: p.current.Start, End: p.current.End, Message: message}
}
