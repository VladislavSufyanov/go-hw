package hw10programoptimization

import "sync"

type Resetter interface {
	Reset()
}

type TypedPool[T any, PT interface {
	*T
	Resetter
}] struct {
	pool sync.Pool
}

func (p *TypedPool[T, PT]) Get() *T {
	return p.pool.Get().(PT)
}

func (p *TypedPool[T, PT]) Put(x PT) {
	if x == nil {
		return
	}
	x.Reset()
	p.pool.Put(x)
}

func NewTypedPool[T any, PT interface {
	*T
	Resetter
}](newFn func() PT) *TypedPool[T, PT] {
	return &TypedPool[T, PT]{
		pool: sync.Pool{
			New: func() any { return newFn() },
		},
	}
}
