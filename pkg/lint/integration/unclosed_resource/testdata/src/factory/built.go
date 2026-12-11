package example

func Built() {
	o := &Option{}
	o.Resource = func() *Resource { return open() }
	consume(o)
}

func Literal() {
	o := &Option{}
	o.Resource = func() *Resource { return &Resource{} }
	consume(o)
}

func LocalInside() {
	o := &Option{}
	o.Resource = func() *Resource {
		r := open()

		return r
	}
	consume(o)
}

func CapturedAssignedInside() {
	var c *Resource
	o := &Option{}
	o.Resource = func() *Resource {
		c = open()

		return c
	}
	consume(o)
	_ = c
}

func Nil() {
	o := &Option{}
	o.Resource = func() *Resource { return nil }
	consume(o)
}

func RecorderBehindInterface() {
	m := &Recorder{}
	o := &Option{}
	o.Closer = func() Closer { return m }
	consume(o)
}

func KeyedBuilt() {
	consume(&Option{Resource: func() *Resource { return open() }})
}

func AnyResult(r *Resource) {
	o := &Option{}
	o.Any = func() any { return r }
	consume(o)
}

func NestedReturn(r *Resource) {
	o := &Option{}
	o.Resource = func() *Resource {
		inner := func() *Resource { return r }
		_ = inner

		return open()
	}
	consume(o)
}

func PairBuilt() {
	o := &Option{}
	o.Pair = func() (*Resource, error) { return open(), nil }
	consume(o)
}
