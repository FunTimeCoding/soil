package example

import "net/http"

func closeChained(c *Chained) {
	c.Close()
}

type Keeper struct {
	chained *Chained
}

func newKeeper(c *Chained) *Keeper {
	return &Keeper{chained: c}
}

func (k *Keeper) Close() {
	k.chained.Close()
}

func PassedToCloser() {
	closeChained(newChained())
}

func PassedToKeeper() {
	k := newKeeper(newChained())
	defer k.Close()
}

type Embedder struct {
	*Chained
}

func newEmbedder(c *Chained) *Embedder {
	return &Embedder{Chained: c}
}

func (e *Embedder) Close() {
	e.Chained.Close()
}

func PassedToEmbedder() {
	e := newEmbedder(newChained())
	defer e.Close()
}

type body struct {
	done chan struct{}
}

func (b *body) Read([]byte) (int, error) {
	return 0, nil
}

func (b *body) Close() error {
	close(b.done)

	return nil
}

func newBody() *body {
	return &body{done: make(chan struct{})}
}

func Requested() {
	r, _ := http.NewRequest(http.MethodPost, "http://example.com", newBody())
	_ = r
}

func closeLater(c *Chained, register func(func())) {
	register(c.Close)
}

func PassedToRegistrar() {
	closeLater(newChained(), func(func()) {})
}
