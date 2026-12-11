package example

type Resource struct {
	done chan struct{}
}

func open() *Resource {
	return &Resource{done: make(chan struct{})}
}

func (r *Resource) Close() {
	close(r.done)
}
