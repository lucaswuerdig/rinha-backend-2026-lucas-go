// Package refblob loads the packed reference dataset produced by cmd/preprocess.
//
// File layout (little-endian):
//
//	[0:8]    magic "RINHAREF"
//	[8:12]   uint32 version
//	[12:16]  uint32 dim
//	[16:24]  uint64 count
//	[24:32]  reserved
//	[32 : 32 + count*dim*4]                  vectors  (float32, row-major)
//	[32 + count*dim*4 : 32 + count*(dim*4+1)] labels  (uint8: 0=legit, 1=fraud)
package refblob

import (
	"encoding/binary"
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	Dim        = 14
	Magic      = "RINHAREF"
	Version    = uint32(1)
	HeaderSize = 32
	LabelLegit = byte(0)
	LabelFraud = byte(1)
)

// Dataset is a memory-mapped reference set. Vectors and Labels alias the mmap
// region directly — no copy. Treat the slices as read-only and call Close to
// release the mapping; retained references become invalid after Close.
type Dataset struct {
	Count   int
	Vectors []float32 // len = Count*Dim, row-major
	Labels  []byte    // len = Count

	raw []byte
}

// Open mmaps the binary blob at path and validates its header.
func Open(path string) (*Dataset, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	fi, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat: %w", err)
	}
	size := fi.Size()
	if size < HeaderSize {
		return nil, fmt.Errorf("file too small: %d bytes", size)
	}

	raw, err := unix.Mmap(int(f.Fd()), 0, int(size), unix.PROT_READ, unix.MAP_SHARED)
	if err != nil {
		return nil, fmt.Errorf("mmap: %w", err)
	}

	if string(raw[0:8]) != Magic {
		_ = unix.Munmap(raw)
		return nil, fmt.Errorf("bad magic: %q", raw[0:8])
	}
	ver := binary.LittleEndian.Uint32(raw[8:12])
	if ver != Version {
		_ = unix.Munmap(raw)
		return nil, fmt.Errorf("unsupported version: %d", ver)
	}
	dim := binary.LittleEndian.Uint32(raw[12:16])
	if dim != Dim {
		_ = unix.Munmap(raw)
		return nil, fmt.Errorf("unexpected dim: %d (want %d)", dim, Dim)
	}
	count := binary.LittleEndian.Uint64(raw[16:24])

	vecBytes := int64(count) * int64(Dim) * 4
	expected := int64(HeaderSize) + vecBytes + int64(count)
	if expected != size {
		_ = unix.Munmap(raw)
		return nil, fmt.Errorf("size mismatch: count=%d implies %d bytes, file is %d", count, expected, size)
	}

	// raw[HeaderSize] is 4-byte aligned (mmap base is page-aligned, HeaderSize=32).
	vecPtr := (*float32)(unsafe.Pointer(&raw[HeaderSize]))
	vectors := unsafe.Slice(vecPtr, int(count)*Dim)
	labels := raw[HeaderSize+vecBytes:]

	return &Dataset{
		Count:   int(count),
		Vectors: vectors,
		Labels:  labels,
		raw:     raw,
	}, nil
}

// Close releases the mmap.
func (d *Dataset) Close() error {
	if d.raw == nil {
		return nil
	}
	err := unix.Munmap(d.raw)
	d.raw = nil
	d.Vectors = nil
	d.Labels = nil
	return err
}

// Vector returns the i-th reference vector (length Dim) as a slice into the mmap.
func (d *Dataset) Vector(i int) []float32 {
	return d.Vectors[i*Dim : (i+1)*Dim]
}
