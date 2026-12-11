package cbyte

/*
#include "cbyte.h"
*/
import "C"
import (
	"unsafe"
)

const (
	// Buffer size limit to use malloc to grow.
	mallocGrowThreshold = 1024
)

type SliceHeader struct {
	Data uintptr
	Len  int
	Cap  int
}

type StringHeader struct {
	Data uintptr
	Len  int
}

// Init makes byte array in C memory, outside of GC's eyes.
func Init(cap int) (uint64, error) {
	if cap <= 0 {
		return 0, ErrInit
	}
	ptr := uint64(C.cbyte_init(C.int(cap)))
	if ptr == 0 {
		return 0, ErrInit
	}
	metricsHandler.Alloc(uint64(cap))
	return ptr, nil
}

// InitHeader makes slice header of byte array.
func InitHeader(len, cap int) (h SliceHeader, _ error) {
	if len < 0 {
		len = 0
	}
	addr, err := Init(cap)
	if err != nil {
		return SliceHeader{}, err
	}
	if len > cap {
		len = cap
	}
	h.Data = uintptr(addr)
	h.Len = len
	h.Cap = cap
	return
}

// InitBytes makes and return byte slice.
func InitBytes(len, cap int) ([]byte, error) {
	h, err := InitHeader(len, cap)
	if err != nil {
		return nil, err
	}
	return Bytes(h), nil
}

// Grow increases capacity of the byte array.
//
// All necessary copying/free will perform implicitly, don't worry about this.
func Grow(addrOld uint64, capOld, cap int) (uint64, error) {
	if capOld > cap {
		return 0, ErrOverflow
	}
	// Using combination of malloc()+memcpy()+free() to grow for short buffers is more efficient than simple using
	// of realloc().
	var addr uint64
	if capOld > mallocGrowThreshold {
		addr = uint64(C.cbyte_grow_r(C.uint64(addrOld), C.int(cap)))
	} else {
		addr = uint64(C.cbyte_grow_m(C.uint64(addrOld), C.int(capOld), C.int(cap)))
	}
	if addr == 0 {
		return 0, ErrGrow
	}
	metricsHandler.Grow(uint64(capOld), uint64(cap))
	return addr, nil
}

// GrowHeader increases capacity of the byte array using SliceHeader.
func GrowHeader(h SliceHeader, cap int) (SliceHeader, error) {
	addr, err := Grow(uint64(h.Data), h.Cap, cap)
	if err != nil {
		return SliceHeader{}, err
	}
	return SliceHeader{
		Data: uintptr(addr),
		Len:  h.Len,
		Cap:  cap,
	}, nil
}

// Memcpy makes a copy of data directly to the addr+offset.
func Memcpy(addr, offset uint64, data []byte) (n int) {
	n = len(data)
	h := SliceHeader{
		Data: uintptr(addr + offset),
		Len:  n,
		Cap:  n,
	}
	b := Bytes(h)
	copy(b, data)
	return n
}

// Release releases cbyte pointer.
func Release(addr uint64, cap int) {
	if addr == 0 {
		return
	}
	C.cbyte_release(C.uint64(addr))
	metricsHandler.Free(uint64(cap))
}

// ReleaseHeader free byte array using SliceHeader.
func ReleaseHeader(h SliceHeader) {
	Release(uint64(h.Data), h.Cap)
}

// ReleaseBytes free underlying cbyte slice.
//
// Caution! Don't try to release non-cbyte slices.
func ReleaseBytes(p []byte) {
	ReleaseHeader(Header(p))
}

// Header converts byte slice to SliceHeader.
func Header(p []byte) SliceHeader {
	return *(*SliceHeader)(unsafe.Pointer(&p))
}

// Bytes composes byte slice from SliceHeader.
func Bytes(h SliceHeader) []byte {
	return *(*[]byte)(unsafe.Pointer(&h))
}

var _ = GrowHeader
