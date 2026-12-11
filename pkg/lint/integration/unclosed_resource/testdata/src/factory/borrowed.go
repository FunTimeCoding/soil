package example

import "testing"

type Holder struct {
	resource *Resource
}

func CapturedFromOutside() {
	r := open()
	defer r.Close()
	o := &Option{}
	o.Resource = func() *Resource { return r }
	consume(o)
}

func FromParameter(r *Resource) {
	o := &Option{}
	o.Resource = func() *Resource { return r }
	consume(o)
}

func FromField(h *Holder) {
	o := &Option{}
	o.Resource = func() *Resource { return h.resource }
	consume(o)
}

func ArrangedInside(t *testing.T) {
	o := &Option{}
	o.Resource = func() *Resource { return arranged(t) }
	consume(o)
}

func AssignedOutsideToo() {
	var c *Resource
	c = open()
	defer c.Close()
	o := &Option{}
	o.Resource = func() *Resource {
		c = open()

		return c
	}
	consume(o)
}

func DeclaredWithValue() {
	var c = open()
	defer c.Close()
	o := &Option{}
	o.Resource = func() *Resource {
		c = open()

		return c
	}
	consume(o)
}

func ResourceBehindInterface(k Closer) {
	o := &Option{}
	o.Closer = func() Closer { return k }
	consume(o)
}

func Cycle() {
	var a, b *Resource
	o := &Option{}
	o.Resource = func() *Resource {
		a = b
		b = a

		return a
	}
	consume(o)
}

func KeyedBorrowed(r *Resource) {
	consume(&Option{Resource: func() *Resource { return r }})
}
