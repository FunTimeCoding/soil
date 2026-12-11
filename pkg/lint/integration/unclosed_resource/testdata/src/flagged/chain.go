package example

func DroppedChain() {
	newClient().Work()
}

func DroppedBuiltChain() {
	newClient().With().Work()
}

type Pool struct {
	view *View
	done chan struct{}
}

type View struct{}

func newPool() *Pool {
	return &Pool{view: &View{}, done: make(chan struct{})}
}

func (p *Pool) View() *View {
	return p.view
}

func (p *Pool) Close() {
	close(p.done)
}

func DroppedLentView() *View {
	return newPool().View()
}

type PoolBuilder struct{}

func newPoolBuilder() *PoolBuilder {
	return &PoolBuilder{}
}

func (b *PoolBuilder) Insecure() *PoolBuilder {
	return b
}

func (b *PoolBuilder) Build() *Pool {
	return &Pool{view: &View{}}
}

func DroppedBuiltView() *View {
	return newPoolBuilder().Insecure().Build().View()
}
