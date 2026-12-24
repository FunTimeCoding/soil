package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/material"
)

func (s *Service) save(
	x context.Context,
	m *material.Material,
	kind constant.CertificateKind,
	name string,
	issuer string,
	replaces string,
) (*record.Record, error) {
	r := record.New(kind, name, m)
	r.Issuer = issuer
	r.Replaces = replaces

	return r, s.store.Create(x, *r)
}
