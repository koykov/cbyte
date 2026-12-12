package victoria

import "github.com/koykov/vmchain"

type Writer interface {
	Alloc(size uint64)
	Grow(sizeOld, sizeNew uint64)
	Free(size uint64)
}

// writer implement cbyte.MetricsWriter interface.
type writer struct{}

func NewWriter() Writer {
	m := &writer{}
	return m
}

func (m writer) Alloc(cap uint64) {
	vmchain.Counter("cbyte_alloc").Add(1)
	vmchain.Gauge("cbyte_mem", nil).Add(float64(cap))
}

func (m writer) Grow(capOld, cap uint64) {
	vmchain.Counter("cbyte_grow").Add(1)
	vmchain.Gauge("cbyte_mem", nil).Add(float64(cap - capOld))
}

func (m writer) Free(cap uint64) {
	vmchain.Counter("cbyte_free").Add(1)
	vmchain.Gauge("cbyte_mem", nil).Add(-float64(cap))
}
