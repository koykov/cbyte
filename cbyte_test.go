package cbyte

import (
	"bytes"
	"testing"
)

var t__ = []byte(`Lorem ipsum dolor sit amet, consectetur adipiscing elit. Curabitur luctus sapien eu velit sodales laoreet. Vestibulum laoreet in ex vel faucibus. Praesent in nibh arcu. In justo velit, ultricies id consequat in, porta volutpat mauris. Maecenas porttitor, mi sed condimentum pretium, enim nisl scelerisque nibh, eget tincidunt orci risus nec velit.`)

func TestCbyte(t *testing.T) {
	t.Run("init", func(t *testing.T) {
		h, err := InitHeader(64, 64)
		if err != nil {
			t.Fatal(err)
		}
		if h.Cap != 64 {
			t.Fail()
		}
		ReleaseHeader(h)
	})
	t.Run("grow", func(t *testing.T) {
		h, err := InitHeader(0, 64)
		if err != nil {
			t.Fatal(err)
		}
		h.Cap = 2048
		addr, err := Grow(uint64(h.Data), 64, 2048)
		if err != nil {
			t.Fatal(err)
		}
		h.Data = uintptr(addr)
		if cap(Bytes(h)) != 2048 {
			t.Fail()
		}
		ReleaseHeader(h)
	})
	t.Run("memcpy", func(t *testing.T) {
		h, err := InitHeader(512, 512)
		if err != nil {
			t.Fatal(err)
		}
		n := Memcpy(uint64(h.Data), 16, t__)
		if n != len(t__) {
			t.Fail()
		}
		b := Bytes(h)
		if !bytes.Equal(t__, b[16:len(t__)+16]) {
			t.Fail()
		}
		ReleaseHeader(h)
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
