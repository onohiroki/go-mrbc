package bytecode

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

func metadataTestIrep(t *testing.T) *Irep {
	t.Helper()
	code, err := EncodeInstruction(nil, OpLOADI8, 1, 7)
	if err != nil {
		t.Fatal(err)
	}
	code, err = EncodeInstruction(code, OpRETURN, 1)
	if err != nil {
		t.Fatal(err)
	}
	return &Irep{
		Nlocals:    2,
		Nregs:      2,
		Code:       code,
		LocalNames: []string{"", "x"},
		Filename:   "meta.rb",
		Lines:      []DebugLine{{Offset: 0, Line: 3}},
	}
}

func sectionIDs(t *testing.T, data []byte) []string {
	t.Helper()
	var ids []string
	pos := binaryHeaderSize
	total := int(binary.BigEndian.Uint32(data[8:12]))
	for pos < total {
		if pos+sectionHeaderSize > total {
			t.Fatalf("truncated section at %d", pos)
		}
		id := string(data[pos : pos+4])
		size := int(binary.BigEndian.Uint32(data[pos+4 : pos+8]))
		ids = append(ids, id)
		pos += size
		if id == sectionEnd {
			break
		}
	}
	return ids
}

func TestDumpCompilerName(t *testing.T) {
	irep := metadataTestIrep(t)
	plain, err := DumpBinary(irep)
	if err != nil {
		t.Fatalf("DumpBinary: %v", err)
	}
	if got := string(plain[12:16]); got != "HSMK" {
		t.Errorf("default compiler name = %q, want HSMK", got)
	}
	if got := string(plain[16:20]); got != "0000" {
		t.Errorf("default compiler version = %q, want 0000", got)
	}
	for _, id := range sectionIDs(t, plain) {
		if id == "META" {
			t.Error("default dump unexpectedly contains META")
		}
	}

	custom, err := DumpBinaryWithOptions(irep, DumpOptions{CompilerName: "PY2M"})
	if err != nil {
		t.Fatalf("custom compiler name: %v", err)
	}
	if got := string(custom[12:16]); got != "PY2M" {
		t.Errorf("compiler name = %q, want PY2M", got)
	}
	if got := string(custom[16:20]); got != "0000" {
		t.Errorf("compiler version = %q, want 0000", got)
	}
	if got, err := ReadBinary(custom); err != nil || !equalIrep(got, irep) {
		t.Fatalf("ReadBinary after compiler name override: %v", err)
	}

	for _, bad := range []string{"PY2", "PY2MX", "A"} {
		if _, err := DumpBinaryWithOptions(irep, DumpOptions{CompilerName: bad}); err == nil {
			t.Errorf("CompilerName(%q) succeeded, want length error", bad)
		}
	}
}

func equalIrep(a, b *Irep) bool {
	return a != nil && b != nil && bytes.Equal(a.Code, b.Code) && a.Nlocals == b.Nlocals && a.Nregs == b.Nregs
}

func stringsJoin(ids []string) string {
	return strings.Join(ids, ",")
}

func TestDumpMetadataSection(t *testing.T) {
	irep := metadataTestIrep(t)
	payload := []byte("rite-meta/1\nlanguage=python\ncompiler=py2mrb\ncompiler_version=0.3.0\nrequires=pylib\n")
	data, err := DumpBinaryWithOptions(irep, DumpOptions{
		DebugInfo:    true,
		CompilerName: "PY2M",
		Metadata:     payload,
	})
	if err != nil {
		t.Fatalf("DumpBinaryWithOptions: %v", err)
	}
	if total := binary.BigEndian.Uint32(data[8:12]); int(total) != len(data) {
		t.Errorf("header total size = %d, file size = %d", total, len(data))
	}
	ids := sectionIDs(t, data)
	want := []string{"IREP", "DBG\x00", "LVAR", "META", "END\x00"}
	if stringsJoin(ids) != stringsJoin(want) {
		t.Fatalf("sections = %v, want %v", ids, want)
	}

	got, found, err := ReadMetadata(data)
	if err != nil {
		t.Fatalf("ReadMetadata: %v", err)
	}
	if !found {
		t.Fatal("ReadMetadata found = false, want true")
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("metadata = %q, want %q", got, payload)
	}
	// ReadMetadata returns a copy; mutating it must not alter the input.
	got[0] = 'X'
	if again, _, err := ReadMetadata(data); err != nil || !bytes.Equal(again, payload) {
		t.Fatalf("ReadMetadata after mutating result = %q, %v", again, err)
	}

	roundTrip, err := ReadBinary(data)
	if err != nil {
		t.Fatalf("ReadBinary: %v", err)
	}
	if !equalIrep(roundTrip, irep) {
		t.Fatal("ReadBinary did not preserve irep with META section")
	}
}

func TestDumpMetadataOrderWithoutDebugOrLVAR(t *testing.T) {
	irep := metadataTestIrep(t)
	payload := []byte("producer-defined")
	data, err := DumpBinaryWithOptions(irep, DumpOptions{
		RemoveLV: true,
		Metadata: payload,
	})
	if err != nil {
		t.Fatal(err)
	}
	ids := sectionIDs(t, data)
	want := []string{"IREP", "META", "END\x00"}
	if stringsJoin(ids) != stringsJoin(want) {
		t.Fatalf("sections = %v, want %v", ids, want)
	}
	if got, found, err := ReadMetadata(data); err != nil || !found || !bytes.Equal(got, payload) {
		t.Fatalf("ReadMetadata = %q found:%v err:%v", got, found, err)
	}
}

func TestReadMetadataAbsentAndErrors(t *testing.T) {
	irep := metadataTestIrep(t)
	plain, err := DumpBinary(irep)
	if err != nil {
		t.Fatal(err)
	}
	if got, found, err := ReadMetadata(plain); err != nil || found || got != nil {
		t.Fatalf("plain ReadMetadata = %q found:%v err:%v, want nil false nil", got, found, err)
	}
	withMeta, err := DumpBinaryWithOptions(irep, DumpOptions{Metadata: []byte("x=1\n")})
	if err != nil {
		t.Fatal(err)
	}

	duplicate := dupMetadataBinary(t, withMeta)
	cases := []struct {
		name string
		data []byte
	}{
		{"empty", nil},
		{"truncated header", withMeta[:10]},
		{"bad identifier", append([]byte("RITX"), withMeta[4:]...)},
		{"bad version", append(append([]byte("RITE"), []byte("0300")...), withMeta[8:]...)},
		{"size too large", func() []byte {
			d := append([]byte(nil), withMeta...)
			d[11] = 0xff
			return d
		}()},
		{"missing END", withMeta[:len(withMeta)-8]},
		{"invalid section size", func() []byte {
			d := append([]byte(nil), withMeta...)
			// First section starts at 20; set its size below the header size.
			binary.BigEndian.PutUint32(d[24:28], 4)
			return d
		}()},
		{"duplicate META", duplicate},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := ReadMetadata(tc.data); err == nil {
				t.Fatal("ReadMetadata succeeded, want error")
			}
		})
	}
}

func dupMetadataBinary(t *testing.T, withMeta []byte) []byte {
	t.Helper()
	// Copy the META section out of withMeta and insert it again before END.
	end := len(withMeta) - 8
	metaStart := bytes.LastIndex(withMeta[:end], []byte("META"))
	if metaStart < binaryHeaderSize {
		t.Fatal("META section not found")
	}
	metaSection := withMeta[metaStart:end]
	out := make([]byte, 0, len(withMeta)+len(metaSection))
	out = append(out, withMeta[:end]...)
	out = append(out, metaSection...)
	out = append(out, withMeta[end:]...)
	binary.BigEndian.PutUint32(out[8:12], uint32(len(out)))
	return out
}

func TestMetadataCodec(t *testing.T) {
	payload, err := EncodeMetadata([]MetadataEntry{
		{Key: "language", Value: "python"},
		{Key: "compiler", Value: "py2mrb"},
		{Key: "compiler_version", Value: "0.3.0"},
		{Key: "requires", Value: "pylib"},
		{Key: "requires", Value: "extra"},
		{Key: "embedded", Value: "pylib"},
		{Key: "module", Value: "demo"},
		{Key: "note", Value: "value"},
	})
	if err != nil {
		t.Fatalf("EncodeMetadata: %v", err)
	}
	want := "rite-meta/1\nlanguage=python\ncompiler=py2mrb\ncompiler_version=0.3.0\nrequires=pylib\nrequires=extra\nembedded=pylib\nmodule=demo\nnote=value\n"
	if string(payload) != want {
		t.Fatalf("payload = %q, want %q", payload, want)
	}
	meta, err := ParseMetadata(payload)
	if err != nil {
		t.Fatalf("ParseMetadata: %v", err)
	}
	if meta.Format != MetadataFormat || meta.Language != "python" || meta.Compiler != "py2mrb" ||
		meta.CompilerVersion != "0.3.0" || meta.Module != "demo" {
		t.Errorf("meta = %+v", meta)
	}
	if !meta.RequiresRuntime("pylib") || !meta.RequiresRuntime("extra") || meta.RequiresRuntime("missing") {
		t.Errorf("requires = %v", meta.Requires)
	}
	if !meta.EmbedsRuntime("pylib") || meta.EmbedsRuntime("missing") {
		t.Errorf("embedded = %v", meta.Embedded)
	}
	if got := meta.Extra["note"]; len(got) != 1 || got[0] != "value" {
		t.Errorf("extra = %v", meta.Extra)
	}

	for _, entry := range []MetadataEntry{
		{Key: "", Value: "x"},
		{Key: "Language", Value: "x"},
		{Key: "k", Value: ""},
		{Key: "k", Value: "a\nb"},
		{Key: "k", Value: "a\rb"},
		{Key: "k", Value: "a\x00b"},
	} {
		if _, err := EncodeMetadata([]MetadataEntry{entry}); err == nil {
			t.Errorf("EncodeMetadata(%+v) succeeded, want error", entry)
		}
	}
	for _, bad := range []string{
		"",
		"other/1\nlanguage=python\n",
		"rite-meta/1\nnoequals\n",
		"rite-meta/1\n=value\n",
		"rite-meta/1\nLanguage=python\n",
		"rite-meta/1\nlanguage=\n",
		"rite-meta/1\nlanguage=python\nlanguage=ruby\n",
		"rite-meta/1\nlanguage=python\n\n",
		"rite-meta/1\nlanguage=python\r\n",
	} {
		if _, err := ParseMetadata([]byte(bad)); err == nil {
			t.Errorf("ParseMetadata(%q) succeeded, want error", bad)
		}
	}
}
