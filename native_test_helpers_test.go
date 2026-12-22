package regex

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func requireNative(t *testing.T, pcre bool) {
	t.Helper()
	missing := ""
	out, e := exec.Command("node", "--version").Output()
	if e != nil || strings.TrimSpace(string(out)) != "v24.19.0" {
		missing = "optional Node v24.19.0 is unavailable"
	}
	if pcre {
		root := os.Getenv("ANCHOR_PCRE2_MODULE")
		if root == "" {
			root = filepath.Join("runtimes", "node_modules", "pcre2-wasm")
		}
		if _, e = os.Stat(filepath.Join(root, "package.json")); e != nil {
			missing = "optional pinned PCRE2 package is unavailable"
		}
	}
	if missing != "" {
		if os.Getenv("ANCHOR_REQUIRE_NATIVE") == "1" {
			t.Fatal(missing)
		}
		t.Skip(missing)
	}
}
