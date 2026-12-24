package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
)

func (s *Service) checkPredecessor(x context.Context, serial string) error {
	if serial == "" {
		return nil
	}

	predecessor, e := s.store.Certificate(x, serial)

	if not_found.Is(e) {
		return validation.New(constant.ReplacesUnknown, serial)
	}

	if e != nil {
		return e
	}

	if constant.AuthorityKind[constant.CertificateKind(predecessor.Kind)] {
		return validation.New(constant.ReplacesAuthority, serial)
	}

	successor, f := s.store.Successor(x, serial)

	if f != nil {
		return f
	}

	if successor != "" {
		return validation.New(constant.ReplacesTaken, serial, successor)
	}

	return nil
}
