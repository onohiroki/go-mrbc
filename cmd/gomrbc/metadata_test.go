package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/onohiroki/go-mrbc/mrbc"
)

func TestCLIStampsMetadata(t *testing.T) {
	dir := t.TempDir()
	src := writeSource(t, dir, "hello.rb", "puts 1\n")
	out := filepath.Join(dir, "hello.mrb")
	code, stdout, stderr := runCLI(t, "-g", "-o", out, src)
	if code != 0 {
		t.Fatalf("exit code = %d (stderr: %s)", code, stderr)
	}
	if stdout != "" || stderr != "" {
		t.Fatalf("stdout = %q, stderr = %q", stdout, stderr)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data[12:16]); got != "GMRC" {
		t.Fatalf("compiler name = %q, want GMRC", got)
	}
	meta, found, err := mrbc.ReadMetadata(data)
	if err != nil || !found {
		t.Fatalf("ReadMetadata: found=%v err=%v", found, err)
	}
	if meta.Language != "ruby" || meta.Compiler != "go-mrbc" || meta.CompilerVersion != mrbc.Version {
		t.Fatalf("metadata = %+v", meta)
	}
}
