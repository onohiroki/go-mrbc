package bytecode

import (
	"encoding/binary"
	"fmt"
	"strings"
	"unicode/utf8"
)

// MetadataFormat is the format line used by the shared rite-meta/1 payload
// carried in the optional META section.
const MetadataFormat = "rite-meta/1"

// Metadata is the decoded contents of a rite-meta/1 META section payload.
type Metadata struct {
	Format          string
	Language        string
	Compiler        string
	CompilerVersion string
	Module          string
	Requires        []string
	Embedded        []string
	Extra           map[string][]string
}

// RequiresRuntime reports whether the bytecode requires the named runtime.
func (m Metadata) RequiresRuntime(name string) bool {
	for _, value := range m.Requires {
		if value == name {
			return true
		}
	}
	return false
}

// EmbedsRuntime reports whether the bytecode embeds the named runtime.
func (m Metadata) EmbedsRuntime(name string) bool {
	for _, value := range m.Embedded {
		if value == name {
			return true
		}
	}
	return false
}

// MetadataEntry is one ordered key=value line in a rite-meta/1 payload.
type MetadataEntry struct {
	Key   string
	Value string
}

// EncodeMetadata builds a rite-meta/1 payload from ordered entries.
func EncodeMetadata(entries []MetadataEntry) ([]byte, error) {
	var b strings.Builder
	b.WriteString(MetadataFormat)
	b.WriteByte('\n')
	for _, entry := range entries {
		if !validMetadataKey(entry.Key) {
			return nil, fmt.Errorf("bytecode: invalid metadata key %q", entry.Key)
		}
		if !validMetadataValue(entry.Value) {
			return nil, fmt.Errorf("bytecode: invalid metadata value for %q", entry.Key)
		}
		b.WriteString(entry.Key)
		b.WriteByte('=')
		b.WriteString(entry.Value)
		b.WriteByte('\n')
	}
	return []byte(b.String()), nil
}

// ParseMetadata decodes a rite-meta/1 META section payload.
func ParseMetadata(payload []byte) (Metadata, error) {
	text := string(payload)
	text = strings.TrimSuffix(text, "\n")
	lines := strings.Split(text, "\n")
	if len(lines) == 0 || lines[0] != MetadataFormat {
		return Metadata{}, fmt.Errorf("bytecode: unsupported META format")
	}
	meta := Metadata{Format: lines[0], Extra: make(map[string][]string)}
	singletons := map[string]*string{
		"language":         &meta.Language,
		"compiler":         &meta.Compiler,
		"compiler_version": &meta.CompilerVersion,
		"module":           &meta.Module,
	}
	for _, line := range lines[1:] {
		key, value, ok := strings.Cut(line, "=")
		if !ok || !validMetadataKey(key) || !validMetadataValue(value) {
			return Metadata{}, fmt.Errorf("bytecode: malformed META entry %q", line)
		}
		switch key {
		case "language", "compiler", "compiler_version", "module":
			dst := singletons[key]
			if *dst != "" {
				return Metadata{}, fmt.Errorf("bytecode: duplicate META key %q", key)
			}
			*dst = value
		case "requires":
			meta.Requires = append(meta.Requires, value)
		case "embedded":
			meta.Embedded = append(meta.Embedded, value)
		default:
			meta.Extra[key] = append(meta.Extra[key], value)
		}
	}
	return meta, nil
}

func validMetadataKey(key string) bool {
	if key == "" {
		return false
	}
	for i := 0; i < len(key); i++ {
		ch := key[i]
		if (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '_' || ch == '.' || ch == '-' {
			continue
		}
		return false
	}
	return true
}

func validMetadataValue(value string) bool {
	if value == "" || !utf8.ValidString(value) {
		return false
	}
	return !strings.ContainsAny(value, "\r\n\x00")
}

// ReadMetadata returns the raw payload of the optional META section from a
// RITE 04.00 binary without decoding any ireps. found is false for ordinary
// binaries that do not carry a META section. The payload format is defined by
// the producer; this package preserves and returns its bytes verbatim.
func ReadMetadata(data []byte) (payload []byte, found bool, err error) {
	if len(data) < binaryHeaderSize {
		return nil, false, fmt.Errorf("bytecode: truncated RITE header")
	}
	if string(data[0:4]) != binaryIdentifier {
		return nil, false, fmt.Errorf("bytecode: invalid binary identifier %q", data[0:4])
	}
	if string(data[4:6]) != binaryMajor || string(data[6:8]) != binaryMinor {
		return nil, false, fmt.Errorf("bytecode: unsupported RITE version %q.%q", data[4:6], data[6:8])
	}
	total := binary.BigEndian.Uint32(data[8:12])
	if total < binaryHeaderSize || uint64(total) > uint64(len(data)) {
		return nil, false, fmt.Errorf("bytecode: invalid binary size %d", total)
	}

	limit := int(total)
	pos := binaryHeaderSize
	for pos < limit {
		if pos+sectionHeaderSize > limit {
			return nil, false, fmt.Errorf("bytecode: truncated section header at offset %d", pos)
		}
		ident := string(data[pos : pos+4])
		size := binary.BigEndian.Uint32(data[pos+4 : pos+8])
		if size < sectionHeaderSize || uint64(pos)+uint64(size) > uint64(limit) {
			return nil, false, fmt.Errorf("bytecode: invalid section %q size %d at offset %d", ident, size, pos)
		}
		switch ident {
		case sectionEnd:
			if size != sectionHeaderSize {
				return nil, false, fmt.Errorf("bytecode: invalid END section size %d", size)
			}
			if !found {
				return nil, false, nil
			}
			return payload, true, nil
		case sectionMeta:
			if found {
				return nil, false, fmt.Errorf("bytecode: duplicate META section")
			}
			start := pos + sectionHeaderSize
			end := pos + int(size)
			payload = append([]byte(nil), data[start:end]...)
			found = true
		}
		pos += int(size)
	}
	return nil, false, fmt.Errorf("bytecode: RITE binary has no END section")
}
