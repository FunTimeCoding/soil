package example

import "testing"

type Arranged struct {
	*Server
}

func NewArranged(t *testing.T) *Arranged {
	return &Arranged{Server: newServer(t)}
}

type Handed struct {
	*Server
}

func NewHanded(s *Server) *Handed {
	return &Handed{Server: s}
}

type Assigned struct {
	*Server
}

func NewAssigned(s *Server) *Assigned {
	result := &Assigned{}
	result.Server = s

	return result
}
