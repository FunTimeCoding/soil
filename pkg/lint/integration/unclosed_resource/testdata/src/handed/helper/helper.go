package helper

import "sync"

type Resource struct {
	done chan struct{}
}

func Open() *Resource {
	return &Resource{done: make(chan struct{})}
}

func (r *Resource) Close() {
	close(r.done)
}

type Holder struct {
	Resource *Resource
}

func (h *Holder) Close() {
	h.Resource.Close()
}

type Leaky struct {
	Resource *Resource
}

func (l *Leaky) Close() {}

func (r *Resource) Name() string {
	return ""
}

var Shared = sync.OnceValue(Open)
