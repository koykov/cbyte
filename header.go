package cbyte

import "unsafe"

type SliceHeader struct {
	Data uintptr
	Len  int
	Cap  int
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

// Header converts byte slice to SliceHeader.
func Header(p []byte) SliceHeader {
	return *(*SliceHeader)(unsafe.Pointer(&p))
}

// HeaderString converts string to SliceHeader.
func HeaderString(s string) SliceHeader {
	type sh struct {
		addr uintptr
		len  int
	}
	h := *(*sh)(unsafe.Pointer(&s))
	return SliceHeader{Data: h.addr, Len: h.len, Cap: h.len}
}

// Grow increases capacity of the byte array using SliceHeader.
func (h *SliceHeader) Grow(cap int) error {
	addr, err := Grow(uint64(h.Data), h.Cap, cap)
	if err != nil {
		return err
	}
	h.Data = uintptr(addr)
	h.Cap = cap
	return nil
}

func (h *SliceHeader) Bytes() []byte {
	return *(*[]byte)(unsafe.Pointer(h))
}

func (h *SliceHeader) String() string {
	return *(*string)(unsafe.Pointer(h))
}

func (h *SliceHeader) Release() {
	Release(uint64(h.Data), h.Cap)
}
