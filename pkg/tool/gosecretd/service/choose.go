package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"strings"
)

func (s *Service) choose(
	x context.Context,
	certificate string,
) error {
	issuers, e := s.client.Issuers(x, s.mount)

	if e != nil {
		return e
	}

	wanted := strings.TrimSpace(certificate)

	for _, i := range issuers {
		if i.Key == "" || strings.TrimSpace(i.Certificate) != wanted {
			continue
		}

		chosen, f := s.client.DefaultIssuer(x, s.mount)

		if f != nil || chosen == i.Identifier {
			return f
		}

		return s.client.SetDefaultIssuer(x, s.mount, i.Identifier)
	}

	return not_found.New(constant.IssuerKind, constant.IssuerSought)
}
