package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestExternalModuleInstallation(t *testing.T) {
	if testing.Short() {
		t.Skip("external compiler smoke")
	}
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Dir(filepath.Dir(file))
	dir := t.TempDir()
	module := "module consumer\n\ngo 1.26.2\n\nrequire github.com/theshantanujoshi/anchor v0.0.0\nreplace github.com/theshantanujoshi/anchor => " + filepath.ToSlash(root) + "\n"
	source := `package main
import("fmt"; anchor "github.com/theshantanujoshi/anchor")
func main(){p,e:=anchor.Compile("a+",anchor.CompileOptions{});if e!=nil{panic(e)};ok,e:=p.Match("aaa");fmt.Println(ok,e)}`
	if e := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(module), 0600); e != nil {
		t.Fatal(e)
	}
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(source), 0600)
	cmd := exec.Command("go", "run", "-mod=mod", ".")
	cmd.Dir = dir
	b, e := cmd.CombinedOutput()
	if e != nil || strings.TrimSpace(string(b)) != "true <nil>" {
		t.Fatalf("%s %v", b, e)
	}
}
