package cbyte

// Cbyte implementation for big byte arrays.

/*
#include "cbyte.h"
*/
import "C"
import "unsafe"

// SliceHeader64 represents runtime representation of a big byte slice.
// Allows to exceed MAXINT limit for length and capacity.
type SliceHeader64 struct {
	Data uintptr
	Len  uint64
	Cap  uint64
}

// Init64 makes big byte array in C memory.
func Init64(cap uint64) (uint64, error) {
	addr := uint64(C.cbyte_init64(C.uint64(cap)))
	if addr == 0 {
		return 0, ErrInit
	}
	metricsHandler.Alloc(cap)
	return addr, nil
}

// InitHeader64 makes return SliceHeader64 of big byte array.
func InitHeader64(len, cap uint64) (h SliceHeader64, _ error) {
	addr, err := Init64(cap)
	if err != nil {
		return SliceHeader64{}, err
	}
	if len > cap {
		len = cap
	}
	h.Data = uintptr(addr)
	h.Len = len
	h.Cap = cap
	return
}

// InitBytes64 makes and return byte slice.
func InitBytes64(len, cap uint64) ([]byte, error) {
	h, err := InitHeader64(len, cap)
	if err != nil {
		return nil, err
	}
	return Bytes64(h), nil
}

// Grow64 increases capacity of the big byte array.
func Grow64(addrOld uint64, capOld, cap uint64) (uint64, error) {
	if capOld > cap {
		return 0, ErrOverflow
	}
	var addr uint64
	if capOld > mallocGrowThreshold {
		addr = uint64(C.cbyte_grow64_r(C.uint64(addrOld), C.uint64(cap)))
	} else {
		addr = uint64(C.cbyte_grow64_m(C.uint64(addrOld), C.uint64(capOld), C.uint64(cap)))
	}
	if addr == 0 {
		return 0, ErrGrow
	}
	metricsHandler.Grow(capOld, cap)
	return addr, nil
}

// GrowHeader64 increases capacity using SliceHeader64.
func GrowHeader64(h SliceHeader64, cap uint64) (SliceHeader64, error) {
	addr, err := Grow64(uint64(h.Data), h.Cap, cap)
	if err != nil {
		return SliceHeader64{}, err
	}
	return SliceHeader64{
		Data: uintptr(addr),
		Len:  h.Len,
		Cap:  cap,
	}, err
}

// Release64 releases cbyte pointer.
func Release64(addr uint64, cap uint64) {
	if addr == 0 {
		return
	}
	C.cbyte_release(C.uint64(addr))
	metricsHandler.Free(cap)
}

// ReleaseHeader64 releases byte array using SliceHeader64.
func ReleaseHeader64(h SliceHeader64) {
	Release(uint64(h.Data), int(h.Cap))
}

// Bytes64 composes byte slice from SliceHeader.
func Bytes64(h SliceHeader64) []byte {
	return *(*[]byte)(unsafe.Pointer(&h))
}
