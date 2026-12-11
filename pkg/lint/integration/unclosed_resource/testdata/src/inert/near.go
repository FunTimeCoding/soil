package example

import (
	"os"
	"sync"
)

type Channel struct {
	done chan struct{}
}

func (c *Channel) Close() {
	close(c.done)
}

type Function struct {
	cancel func()
}

func (f *Function) Close() {
	f.cancel()
}

type Goroutine struct {
	stopped bool
}

func (g *Goroutine) Start() {
	go func() {}()
}

func (g *Goroutine) Close() {
	g.stopped = true
}

type Holding struct {
	file *os.File
}

func (h *Holding) Close() {}

type Container struct {
	files []*os.File
}

func (c *Container) Close() {}

var closedCount int

type Outside struct{}

func (o *Outside) Close() {
	closedCount++
}

type Method struct {
	stopped bool
}

func (m *Method) stop() {
	m.stopped = true
}

func (m *Method) Close() {
	m.stop()
}

type gate struct{}

func (g *gate) Lock() {}

type Gated struct {
	gate gate
}

func (g *Gated) Close() {
	g.gate.Lock()
}

type Closure struct {
	once sync.Once
}

func (c *Closure) Close() {
	c.once.Do(func() {})
}

type Trying struct {
	mutex sync.Mutex
}

func (t *Trying) Close() {
	t.mutex.TryLock()
}

var globalMutex sync.Mutex

type Global struct{}

func (g *Global) Close() {
	globalMutex.Lock()
}

var closedFlag bool

type Assigned struct{}

func (a *Assigned) Close() {
	closedFlag = true
}

type Counter int

func (c *Counter) Close() {
	*c++
}

type Late struct {
	cancel func()
	closed int
}

func (l *Late) Close() {
	l.cancel()
	l.closed++
}

func newLate() *Late { return &Late{} }

type ParentOfResource struct {
	channel *Channel
	closed  int
}

func (p *ParentOfResource) Close() {
	p.closed++
}

func newParentOfResource() *ParentOfResource { return &ParentOfResource{} }

func newTrying() *Trying { return &Trying{} }

func newGlobal() *Global { return &Global{} }

func newAssigned() *Assigned { return &Assigned{} }

func newCounter() *Counter { return new(Counter) }

func newChannel() *Channel { return &Channel{} }

func newFunction() *Function { return &Function{} }

func newGoroutine() *Goroutine { return &Goroutine{} }

func newHolding() *Holding { return &Holding{} }

func newContainer() *Container { return &Container{} }

func newOutside() *Outside { return &Outside{} }

func newMethod() *Method { return &Method{} }

func newGated() *Gated { return &Gated{} }

func newClosure() *Closure { return &Closure{} }

func DroppedNear() {
	a := newChannel()
	b := newFunction()
	c := newGoroutine()
	d := newHolding()
	e := newContainer()
	f := newOutside()
	g := newMethod()
	h := newGated()
	i := newClosure()
	j := newTrying()
	k := newGlobal()
	l := newAssigned()
	m := newCounter()
	n := newLate()
	o := newParentOfResource()
	inspect(a, b, c, d, e, f, g, h, i, j, k, l, m, n, o)
}
