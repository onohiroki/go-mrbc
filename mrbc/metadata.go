package mrbc

import (
	"fmt"

	"github.com/onohiroki/go-mrbc/bytecode"
)

// CompilerName is written to the RITE binary header compiler-name field by
// go-mrbc's compiler entry points.
const CompilerName = "GMRC"

// Metadata is the decoded contents of a RITE META section.
type Metadata = bytecode.Metadata

func metadataPayload() ([]byte, error) {
	return bytecode.EncodeMetadata([]bytecode.MetadataEntry{
		{Key: "language", Value: "ruby"},
		{Key: "compiler", Value: "go-mrbc"},
		{Key: "compiler_version", Value: Version},
	})
}

// ReadMetadata returns the metadata recorded in a RITE 04.00 binary's META
// section without decoding or executing its ireps. found is false for
// binaries without a META section.
func ReadMetadata(data []byte) (meta Metadata, found bool, err error) {
	payload, found, err := bytecode.ReadMetadata(data)
	if err != nil {
		return Metadata{}, false, fmt.Errorf("mrbc: %w", err)
	}
	if !found {
		return Metadata{}, false, nil
	}
	meta, err = bytecode.ParseMetadata(payload)
	if err != nil {
		return Metadata{}, false, fmt.Errorf("mrbc: %w", err)
	}
	return meta, true, nil
}

func addCompilerMetadata(opts bytecode.DumpOptions) (bytecode.DumpOptions, error) {
	if opts.CompilerName == "" {
		opts.CompilerName = CompilerName
	}
	if len(opts.Metadata) == 0 {
		payload, err := metadataPayload()
		if err != nil {
			return bytecode.DumpOptions{}, err
		}
		opts.Metadata = payload
	}
	return opts, nil
}
