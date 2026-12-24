package native

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"os"
	"os/exec"
	"time"
)

//go:embed pcre_native.py
var pcreNativeWorker string

func RunPCRE2(ctx context.Context, q Request, timeout time.Duration) (Response, error) {
	if ctx == nil {
		return Response{}, &Error{Code: "invalid_context"}
	}
	if timeout <= 0 || timeout > time.Second {
		return Response{}, &Error{Code: "invalid_timeout"}
	}
	if len(q.Pattern) > 4096 || len(q.Input) > 1<<20 {
		return Response{}, &Error{Code: "native_input_limit"}
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	data, e := json.Marshal(q)
	if e != nil {
		return Response{}, &Error{Code: "native_protocol"}
	}
	python := os.Getenv("ANCHOR_PYTHON")
	if python == "" {
		python = "python"
	}
	cmd := exec.CommandContext(ctx, python, "-I", "-c", pcreNativeWorker)
	cmd.Stdin = bytes.NewReader(data)
	var out boundedBuffer
	cmd.Stdout = &out
	cmd.Stderr = &boundedBuffer{}
	if e = cmd.Run(); e != nil {
		if ctx.Err() != nil {
			return Response{}, &Error{Code: "execution_limit"}
		}
		return Response{}, &Error{Code: "pcre2_native_unavailable"}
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
