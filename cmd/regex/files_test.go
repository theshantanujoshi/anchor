package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileBatchJSONL(t *testing.T) {
	dir := t.TempDir()
	first, second := filepath.Join(dir, "first.txt"), filepath.Join(dir, "second.txt")
	if err := os.WriteFile(first, []byte("éa\r\na"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, []byte("a\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, missing := range []bool{false, true} {
		args := []string{"-test.run=^TestCLIProcess$", "--", "scan", "--dialect", "project-v1", "a", first, second}
		if missing {
			args = append(args, filepath.Join(dir, "missing.txt"))
		}
		cmd := exec.Command(os.Args[0], args...)
		cmd.Env = append(os.Environ(), "REGEX_CLI_TEST=1")
		out, err := cmd.CombinedOutput()
		if (err != nil) != missing || strings.Count(string(out), `"File":`) != 3 || !strings.Contains(string(out), `"Column":2`) || !strings.Contains(string(out), `"Start":5`) {
			t.Fatalf("%s %v", out, err)
		}
	}
}
