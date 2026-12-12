package cbyte

import (
	"bytes"
	"errors"
	"testing"
)

var t__ = []byte(`Lorem ipsum dolor sit amet, consectetur adipiscing elit. Curabitur luctus sapien eu velit sodales laoreet. Vestibulum laoreet in ex vel faucibus. Praesent in nibh arcu. In justo velit, ultricies id consequat in, porta volutpat mauris. Maecenas porttitor, mi sed condimentum pretium, enim nisl scelerisque nibh, eget tincidunt orci risus nec velit.`)

func TestCbyte(t *testing.T) {
	t.Run("init", func(t *testing.T) {
		h, err := InitHeader(4, 8)
		if err != nil {
			t.Fatal(err)
		}
		if h.Len != 4 || h.Cap != 8 {
			t.Fatalf("got len=%d cap=%d", h.Len, h.Cap)
		}
		h.Release()
	})

	t.Run("grow", func(t *testing.T) {
		h, err := InitHeader(0, 8)
		if err != nil {
			t.Fatal(err)
		}
		Memcpy(uint64(h.Data), 0, bytes.Repeat([]byte{'a'}, 8))
		h.Len = 8
		if err := h.Grow(64); err != nil {
			t.Fatal(err)
		}
		Memcpy(uint64(h.Data), 8, bytes.Repeat([]byte{'b'}, 56))
		h.Len = 64
		if err := h.Grow(128); err != nil {
			t.Fatal(err)
		}
		b := h.Bytes()
		if !bytes.Equal(b[:8], bytes.Repeat([]byte{'a'}, 8)) ||
			!bytes.Equal(b[8:], bytes.Repeat([]byte{'b'}, 56)) {
			t.Fatal("data lost after grow")
		}
		h.Release()
	})

	t.Run("header", func(t *testing.T) {
		h, err := InitHeader(5, 8)
		if err != nil {
			t.Fatal(err)
		}
		Memcpy(uint64(h.Data), 0, []byte("hello"))
		if got := h.String(); got != "hello" {
			t.Fatalf("string: got %q", got)
		}
		if got := Header(h.Bytes()); got != h {
			t.Fatalf("header: got %+v, want %+v", got, h)
		}
		if got := HeaderString(h.String()); got.Data != h.Data || got.Len != 5 {
			t.Fatalf("string header: got %+v", got)
		}
		h.Release()
	})

	t.Run("memcpy", func(t *testing.T) {
		h, err := InitHeader(512, 512)
		if err != nil {
			t.Fatal(err)
		}
		n := Memcpy(uint64(h.Data), 16, t__)
		if n != len(t__) {
			t.Fatalf("got %d, want %d", n, len(t__))
		}
		if b := h.Bytes(); !bytes.Equal(t__, b[16:len(t__)+16]) {
			t.Fatal("data mismatch")
		}
		h.Release()
	})

	t.Run("errors", func(t *testing.T) {
		if _, err := Init(0); !errors.Is(err, ErrInit) {
			t.Fatalf("Init(0): got %v", err)
		}
		h := SliceHeader{Cap: 8}
		if err := h.Grow(4); !errors.Is(err, ErrOverflow) {
			t.Fatalf("Grow: got %v", err)
		}
	})

	t.Run("release", func(t *testing.T) {
		h, err := InitHeader(4, 4)
		if err != nil {
			t.Fatal(err)
		}
		ReleaseBytes(h.Bytes())

		h, err = InitHeader(4, 4)
		if err != nil {
			t.Fatal(err)
		}
		ReleaseString(h.String())
	})
}

func BenchmarkCbyte(b *testing.B) {
	b.Run("memcpy", func(b *testing.B) {
		b.ReportAllocs()
		h, err := Init(512)
		if err != nil {
			b.Fatal(err)
		}
		for i := 0; i < b.N; i++ {
			Memcpy(h, 0, t__)
		}
		Release(h, 512)
	})
}
