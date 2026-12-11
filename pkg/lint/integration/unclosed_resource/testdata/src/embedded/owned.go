package example

import (
	"net/http"
	"testing"
)

type Named struct {
	Server *Server
}

func NewNamed(t *testing.T) *Named {
	return &Named{Server: newServer(t)}
}

type Bundle struct {
	Server *Server
}

func newBundle(t *testing.T) *Bundle {
	result := &Bundle{Server: openServer()}
	t.Cleanup(result.Server.Close)

	return result
}

type Holder struct {
	*Bundle
}

func NewHolder(t *testing.T) *Holder {
	return &Holder{Bundle: newBundle(t)}
}

type Built struct {
	*Server
}

func NewBuilt() *Built {
	return &Built{Server: openServer()}
}

type Literal struct {
	*Server
}

func NewLiteral() *Literal {
	r, _ := http.Get("http://example.com")

	return &Literal{Server: &Server{response: r}}
}

type Releasing struct {
	*Server
}

func NewReleasing(s *Server) *Releasing {
	return &Releasing{Server: s}
}

func (r *Releasing) Close() {
	r.Server.Close()
}

type Empty struct {
	*Server
}

func NewEmpty() *Empty {
	return &Empty{Server: nil}
}
