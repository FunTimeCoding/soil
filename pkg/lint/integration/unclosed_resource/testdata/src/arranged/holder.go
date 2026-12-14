package example

import "testing"

type Tester struct {
	Server *Server
}

func NewTester(t *testing.T) *Tester {
	return &Tester{Server: newServer(t)}
}

func newTesterByField(t *testing.T) *Tester {
	result := &Tester{}
	result.Server = newServer(t)

	return result
}

func UseTester(t *testing.T) {
	NewTester(t).Server.Ping()
	newTesterByField(t).Server.Ping()
}

func (o *Tester) Served() *Server {
	return o.Server
}

func servedFromTester(t *testing.T) *Server {
	v := NewTester(t)

	return v.Served()
}

func serverFromTester(t *testing.T) *Server {
	v := NewTester(t)

	return v.Server
}

func UseServedFromTester(t *testing.T) {
	served := servedFromTester(t)
	served.Ping()
	server := serverFromTester(t)
	server.Ping()
}
