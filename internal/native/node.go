// Package native isolates optional external runtimes behind killed-process
// budgets. No pattern/input is interpolated into executable code.
package native

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"os/exec"
	"time"
)

//go:embed worker.cjs
var worker string

//go:embed pcre.cjs
var pcreWorker string

type Request struct {
	ProjectReferences bool              `json:"project_references,omitempty"`
	FoldMap           map[string]string `json:"fold_map,omitempty"`
	OriginalCaptures  int               `json:"original_captures,omitempty"`
	Units             []uint16          `json:"units,omitempty"`
	Limits            map[string]uint32 `json:"limits,omitempty"`
	Runtime           string            `json:"runtime"`
	Op                string            `json:"op"`
	Pattern           string            `json:"pattern"`
	Flags             string            `json:"flags"`
	Input             string            `json:"input"`
	Offset            int               `json:"offset"`
}
type Response struct {
	LastIndex      int `json:"last_index"`
	Names          map[string]int
	RuntimeVersion string  `json:"runtime_version"`
	ErrorOffset    *int    `json:"error_offset"`
	Captures       int     `json:"captures"`
	Error          string  `json:"error"`
	Spans          [][]int `json:"spans"`
	Valid          bool    `json:"valid"`
}
type Error struct{ Code string }

func (e *Error) Error() string { return e.Code }

type boundedBuffer struct{ bytes.Buffer }

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if b.Len()+len(p) > 4<<20 {
		return 0, errors.New("native_output_limit")
	}
	return b.Buffer.Write(p)
}
func Run(ctx context.Context, q Request, timeout time.Duration) (Response, error) {
	if timeout <= 0 || timeout > time.Second {
		return Response{}, &Error{Code: "invalid_timeout"}
	}
	if len(q.Pattern) > 4096 || len(q.Input) > 1<<20 || len(q.Units) > 1<<20 {
		return Response{}, &Error{Code: "native_input_limit"}
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	data, _ := json.Marshal(q)
	source := worker
	if q.Runtime == "pcre2" {
		source = pcreWorker + "\nconst q=JSON.parse(fs.readFileSync(0,'utf8'));pcre(q).then(x=>process.stdout.write(JSON.stringify(x))).catch(()=>process.stdout.write(JSON.stringify({error:'pcre2_failure'})));"
	}
	cmd := exec.CommandContext(ctx, "node", "--max-old-space-size=96", "-e", source)
	cmd.Stdin = bytes.NewReader(data)
	var out boundedBuffer
	cmd.Stdout = &out
	cmd.Stderr = &boundedBuffer{}
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return Response{}, &Error{Code: "execution_limit"}
		}
		return Response{}, &Error{Code: "node_unavailable"}
	}
	var r Response
	if json.Unmarshal(out.Bytes(), &r) != nil {
		return r, &Error{Code: "native_protocol"}
	}
	if r.Error != "" {
		return r, &Error{Code: r.Error}
	}
	return r, nil
}
