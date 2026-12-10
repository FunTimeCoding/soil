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
