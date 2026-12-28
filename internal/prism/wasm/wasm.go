package wasm

import (
	"context"

	"github.com/onohiroki/go-mrbc/internal/prism/_prismwasm"
)

// Runtime wraps a wasm2go-translated Prism instance.
type Runtime struct {
	mod *prismwasm.Module
}

// NewRuntime instantiates prism with wasm2go's default configuration.
func NewRuntime(ctx context.Context) (*Runtime, error) {
	return &Runtime{mod: prismwasm.New()}, nil
}

func (r *Runtime) Close(ctx context.Context) error {
	r.mod.ReleaseMemory()
	return nil
}

func (r *Runtime) Calloc(ctx context.Context, size uint64, count uint64) (uint64, error) {
	return uint64(uint32(r.mod.Calloc(int32(uint32(size)), int32(uint32(count))))), nil
}

func (r *Runtime) Free(ctx context.Context, ptr uint64) error {
	r.mod.Free(int32(uint32(ptr)))
	return nil
}

func (r *Runtime) BufferSizeOf(ctx context.Context) (uint64, error) {
	return uint64(uint32(r.mod.PmBufferSizeof())), nil
}

func (r *Runtime) BufferInit(ctx context.Context, bufferPtr uint64) error {
	r.mod.PmBufferInit(int32(uint32(bufferPtr)))
	return nil
}

func (r *Runtime) BufferValue(ctx context.Context, bufferPtr uint64) (uint64, error) {
	return uint64(uint32(r.mod.PmBufferValue(int32(uint32(bufferPtr))))), nil
}

func (r *Runtime) BufferLength(ctx context.Context, bufferPtr uint64) (uint64, error) {
	return uint64(uint32(r.mod.PmBufferLength(int32(uint32(bufferPtr))))), nil
}

func (r *Runtime) BufferFree(ctx context.Context, bufferPtr uint64) error {
	r.mod.PmBufferFree(int32(uint32(bufferPtr)))
	return nil
}

func (r *Runtime) SerializeParse(ctx context.Context, bufferPtr, sourcePtr, sourceLen, optPtr uint64) (uint64, error) {
	r.mod.PmSerializeParse(int32(uint32(bufferPtr)), int32(uint32(sourcePtr)), int32(uint32(sourceLen)), int32(uint32(optPtr)))
	return 0, nil
}

func (r *Runtime) MemoryWrite(ptr uint64, data []byte) bool {
	mem := r.mod.Memory()
	if ptr > uint64(len(mem)) || uint64(len(data)) > uint64(len(mem))-ptr {
		return false
	}
	copy(mem[int(ptr):int(ptr)+len(data)], data)
	return true
}

func (r *Runtime) MemoryRead(offset uint64, byteCount uint64) ([]byte, bool) {
	mem := r.mod.Memory()
	if offset > uint64(len(mem)) || byteCount > uint64(len(mem))-offset {
		return nil, false
	}
	return mem[int(offset) : int(offset)+int(byteCount)], true
}
