//go:build windows && (amd64 || arm64)

package prismwasm

import (
	"errors"
	"fmt"
	"sync"
	"syscall"
	"unsafe"
)

// Linear memories on 64-bit Windows use the same guarded reservation as on
// 64-bit Linux and macOS. VirtualAlloc reserves the whole limit plus guard
// range as inaccessible address space; committing pages as the memory grows
// opens only the pages the guest owns. An access outside those pages faults
// and the export entry points turn the fault into a wasm out-of-bounds trap.

const linearMemoryReserve = linearMemoryLimit + linearMemoryGuard

const guardedLinearMemory = true

const (
	windowsMemCommit   = 0x00001000
	windowsMemReserve  = 0x00002000
	windowsMemDecommit = 0x00004000
	windowsMemRelease  = 0x00008000

	windowsPageNoAccess  = 0x01
	windowsPageReadWrite = 0x04
)

// kernel32.dll is a known system DLL: syscall.LoadDLL resolves it from the
// system directory instead of searching the application directory.
var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	procVirtualAlloc = kernel32.NewProc("VirtualAlloc")
	procVirtualFree  = kernel32.NewProc("VirtualFree")
	linearMappings   = struct {
		sync.Mutex
		length map[uintptr]int
	}{length: map[uintptr]int{}}
)

func windowsVirtualAlloc(addr, size uintptr, allocType, protect uint32) (uintptr, error) {
	r1, _, err := procVirtualAlloc.Call(addr, size, uintptr(allocType), uintptr(protect))
	if r1 != 0 {
		return r1, nil
	}
	if errno, ok := err.(syscall.Errno); ok && errno == 0 {
		return 0, errors.New("VirtualAlloc failed")
	}
	return 0, err
}

func windowsVirtualFree(addr, size uintptr, freeType uint32) error {
	r1, _, err := procVirtualFree.Call(addr, size, uintptr(freeType))
	if r1 != 0 {
		return nil
	}
	if errno, ok := err.(syscall.Errno); ok && errno == 0 {
		return errors.New("VirtualFree failed")
	}
	return err
}

// newLinearMemory reserves the limit plus guard range and commits minBytes.
// A reserved memory never moves, so the pointer the guest code caches stays
// valid as the memory grows.
func newLinearMemory(minBytes, capBytes, limit uint64) (mem, reserve []byte, err error) {
	_ = capBytes
	minBytes = min(minBytes, limit)
	size := limit + linearMemoryGuard
	ptr, err := windowsVirtualAlloc(0, uintptr(size), windowsMemReserve, windowsPageNoAccess)
	if err != nil {
		return nil, nil, fmt.Errorf("reserving linear memory: %w", err)
	}
	reserve = unsafe.Slice((*byte)(unsafe.Pointer(ptr)), int(size))
	linearMappings.Lock()
	linearMappings.length[ptr] = int(size)
	linearMappings.Unlock()
	if err := commitLinearMemory(reserve, 0, minBytes); err != nil {
		return nil, nil, errors.Join(err, releaseReservation(reserve))
	}
	return reserve[:minBytes:minBytes], reserve, nil
}

// commitLinearMemory commits reserve[from:to] as readable and writable. The
// newly committed pages read as zero, as freshly grown wasm memory must.
func commitLinearMemory(reserve []byte, from, to uint64) error {
	if from == to {
		return nil
	}
	if from > to || to > uint64(len(reserve)) {
		return fmt.Errorf("committing linear memory: range [%d,%d) outside reservation of %d bytes", from, to, len(reserve))
	}
	base := uintptr(unsafe.Pointer(unsafe.SliceData(reserve)))
	if _, err := windowsVirtualAlloc(base+uintptr(from), uintptr(to-from), windowsMemCommit, windowsPageReadWrite); err != nil {
		return fmt.Errorf("committing linear memory: %w", err)
	}
	return nil
}

// decommitLinearMemory makes reserve[from:to] inaccessible and releases the
// committed pages. Recommitting the range opens it again as zeroed pages.
func decommitLinearMemory(reserve []byte, from, to uint64) error {
	if from >= to {
		return nil
	}
	if to > uint64(len(reserve)) {
		return fmt.Errorf("closing linear memory: range [%d,%d) outside reservation of %d bytes", from, to, len(reserve))
	}
	base := uintptr(unsafe.Pointer(unsafe.SliceData(reserve)))
	if err := windowsVirtualFree(base+uintptr(from), uintptr(to-from), windowsMemDecommit); err != nil {
		return fmt.Errorf("closing linear memory: %w", err)
	}
	return nil
}

func releaseLinearMemory(mem []byte) {
	if err := releaseReservation(mem); err != nil {
		panic("wasm2go: " + err.Error())
	}
}

func releaseReservation(mem []byte) error {
	if len(mem) == 0 {
		return errors.New("releasing linear memory: empty mapping")
	}
	base := unsafe.SliceData(mem)
	ptr := uintptr(unsafe.Pointer(base))
	linearMappings.Lock()
	_, ok := linearMappings.length[ptr]
	delete(linearMappings.length, ptr)
	linearMappings.Unlock()
	if !ok {
		return fmt.Errorf("releasing linear memory: %p is not the start of a linear memory mapping", base)
	}
	if err := windowsVirtualFree(ptr, 0, windowsMemRelease); err != nil {
		return fmt.Errorf("releasing linear memory: %w", err)
	}
	return nil
}

func isLinearMapping(mem []byte) bool {
	_, ok := linearMappingReservation(mem)
	return ok
}

func linearMappingReservation(mem []byte) ([]byte, bool) {
	if len(mem) == 0 {
		return nil, false
	}
	base := unsafe.SliceData(mem)
	ptr := uintptr(unsafe.Pointer(base))
	linearMappings.Lock()
	length, ok := linearMappings.length[ptr]
	linearMappings.Unlock()
	if !ok {
		return nil, false
	}
	return unsafe.Slice(base, length), true
}

// zeroLinearPages leaves the zeroing to fillZero's clear: Windows has no
// operation that atomically decommits and recommits a page range without
// risking an uncommitted hole on failure.
func zeroLinearPages([]byte) bool { return false }
