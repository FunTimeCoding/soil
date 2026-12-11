package example

import "example/child"

type Parent struct {
	children []*child.Recorder
	first    *child.Recorder
	closed   int
}

func newParent() *Parent {
	return &Parent{}
}

func (p *Parent) Close() {
	p.closed++
}

func DroppedParent() {
	p := newParent()
	inspect(p)
}
