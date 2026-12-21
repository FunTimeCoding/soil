package example

import (
	"errors"
	"sync"
	"testing"
)

type Closer interface {
	Close()
}

type Resource struct {
	done chan struct{}
}

func (r *Resource) Close() {
	close(r.done)
}

func open() *Resource {
	return &Resource{done: make(chan struct{})}
}

func arranged(t *testing.T) *Resource {
	result := open()
	t.Cleanup(result.Close)

	return result
}

type Recorder struct {
	closed int
	mutex  sync.Mutex
}

func (r *Recorder) Close() {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.closed++
}

type Option struct {
	Resource func() *Resource
	Pair     func() (*Resource, error)
	Closer   func() Closer
	Any      func() any
}

func consume(*Option) {}

var errNotOpened = errors.New("not opened")
