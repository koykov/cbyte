package cbyte

/*
#include "cbyte.h"
*/
import "C"

// Buffer size limit to use malloc to grow.
const mallocGrowThreshold = 1024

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

// InitBytes makes and return byte slice.
func InitBytes(len, cap int) ([]byte, error) {
	h, err := InitHeader(len, cap)
	if err != nil {
		return nil, err
	}
	return h.Bytes(), nil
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

// Memcpy makes a copy of data directly to the addr+offset.
func Memcpy(addr, offset uint64, data []byte) (n int) {
	n = len(data)
	h := SliceHeader{
		Data: uintptr(addr + offset),
		Len:  n,
		Cap:  n,
	}
	b := h.Bytes()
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

// ReleaseBytes free underlying cbyte array.
//
// Caution! Don't try to release non-cbyte slices.
func ReleaseBytes(p []byte) {
	h := Header(p)
	h.Release()
}

// ReleaseString free underlying cbyte array.
//
// Caution! Don't try to release non-cbyte strings.
// String doesn't keep capacity, so use SliceHeader.Release instead.
func ReleaseString(s string) {
	h := HeaderString(s)
	h.Release()
}
