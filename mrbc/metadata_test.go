package mrbc_test

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onohiroki/go-mrbc/bytecode"
	"github.com/onohiroki/go-mrbc/mrbc"
)

func testSectionIDs(data []byte) []string {
	var ids []string
	pos := 20
	total := int(binary.BigEndian.Uint32(data[8:12]))
	for pos < total {
		id := string(data[pos : pos+4])
		size := int(binary.BigEndian.Uint32(data[pos+4 : pos+8]))
		ids = append(ids, id)
		pos += size
		if id == "END\x00" {
			break
		}
	}
	return ids
}

func writeMetadataSource(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "meta.rb")
	if err := os.WriteFile(path, []byte("def f\n  x = 1\n  x\nend\nputs f\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCompileFileMetadata(t *testing.T) {
	ctx := context.Background()
	path := writeMetadataSource(t)
	data, err := mrbc.CompileFile(ctx, path, mrbc.Options{DebugInfo: true})
	if err != nil {
		t.Fatalf("CompileFile: %v", err)
	}
	if got := string(data[0:4]); got != "RITE" {
		t.Fatalf("identifier = %q", got)
	}
	if got := string(data[4:8]); got != "0400" {
		t.Fatalf("version = %q", got)
	}
	if got := string(data[12:16]); got != "GMRC" {
		t.Errorf("compiler name = %q, want GMRC", got)
	}
	if got := string(data[16:20]); got != "0000" {
		t.Errorf("compiler version field = %q, want 0000", got)
	}
	ids := strings.Join(testSectionIDs(data), ",")
	want := "IREP,DBG\x00,LVAR,META,END\x00"
	if ids != want {
		t.Fatalf("sections = %s, want %s", ids, want)
	}
	meta, found, err := mrbc.ReadMetadata(data)
	if err != nil {
		t.Fatalf("ReadMetadata: %v", err)
	}
	if !found {
		t.Fatal("META section not found")
	}
	if meta.Format != bytecode.MetadataFormat || meta.Language != "ruby" ||
		meta.Compiler != "go-mrbc" || meta.CompilerVersion != mrbc.Version ||
		meta.Module != "" || len(meta.Requires) != 0 || len(meta.Embedded) != 0 {
		t.Errorf("metadata = %+v", meta)
	}
	if _, err := bytecode.ReadBinary(data); err != nil {
		t.Fatalf("ReadBinary: %v", err)
	}
}

func TestDumpWithOptionsMetadataAndRemoveLV(t *testing.T) {
	ctx := context.Background()
	irep, err := mrbc.Compile(ctx, []byte("def f\n  x = 1\n  x\nend\n"), mrbc.Options{FilePath: "meta.rb"})
	if err != nil {
		t.Fatal(err)
	}
	data, err := mrbc.DumpWithOptions(irep, bytecode.DumpOptions{RemoveLV: true})
	if err != nil {
		t.Fatalf("DumpWithOptions: %v", err)
	}
	ids := strings.Join(testSectionIDs(data), ",")
	if ids != "IREP,META,END\x00" {
		t.Fatalf("sections = %s, want IREP,META,END", ids)
	}
	meta, found, err := mrbc.ReadMetadata(data)
	if err != nil || !found {
		t.Fatalf("ReadMetadata: %+v found=%v err=%v", meta, found, err)
	}
	if meta.Language != "ruby" || meta.Compiler != "go-mrbc" || meta.CompilerVersion != mrbc.Version {
		t.Errorf("metadata = %+v", meta)
	}
}

func TestReadMetadataAbsentForPlainBytecode(t *testing.T) {
	ctx := context.Background()
	irep, err := mrbc.Compile(ctx, []byte("x = 1\n"), mrbc.Options{FilePath: "plain.rb"})
	if err != nil {
		t.Fatal(err)
	}
	plain, err := bytecode.DumpBinary(irep)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(plain[12:16]); got != "HSMK" {
		t.Fatalf("plain compiler name = %q, want HSMK", got)
	}
	if _, found, err := mrbc.ReadMetadata(plain); err != nil || found {
		t.Fatalf("ReadMetadata found=%v err=%v, want false nil", found, err)
	}
	if _, _, err := mrbc.ReadMetadata(plain[:10]); err == nil {
		t.Fatal("ReadMetadata succeeded on truncated binary")
	}
}
