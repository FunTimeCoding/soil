package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/distinguished_name"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/issue_request"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/name_constraint"
)

func (s *Service) CreateAuthority(
	x context.Context,
	b *server.AuthorityBody,
) (*record.Record, error) {
	_, e := s.store.Authority(x, b.Name)

	if e == nil {
		return nil, conflict.Format(constant.AuthorityLive, b.Name)
	}

	if !not_found.Is(e) {
		return nil, e
	}

	if s.inVault(b.Name) {
		return nil, validation.New(constant.VaultCreation, b.Name)
	}

	kind := constant.CertificateKind(b.Kind)
	n := distinguished_name.New()
	n.CommonName = b.CommonName
	n.Country = text(b.Country)
	n.Province = text(b.Province)
	n.Organization = text(b.Organization)
	year := validYear(b.ValidYear, kind)
	permitted, h := permittedKind(b.PermittedKind)

	if h != nil {
		return nil, h
	}

	if kind == constant.KindRoot && len(permitted) > 0 {
		return nil, validation.New("a root issues no leaf kind")
	}

	if kind == constant.KindRoot {
		c, i := rootConstraint(
			slice(b.PermittedDomain),
			slice(b.PermittedAddress),
		)

		if i != nil {
			return nil, i
		}

		root, j := certificate_authority.NewRoot(n, c, year, s.clock())

		if j != nil {
			return nil, j
		}

		return s.save(x, root.Material(), kind, b.Name, "", "")
	}

	parent, f := s.signingAuthority(x, constant.RootAuthority)

	if f != nil {
		return nil, f
	}

	c, g := name_constraint.Parse(
		slice(b.PermittedDomain),
		slice(b.PermittedAddress),
	)

	if g != nil {
		return nil, g
	}

	if i := parent.CheckConstraint(c); i != nil {
		return nil, i
	}

	r := issue_request.New()
	r.Kind = kind
	r.Name = n
	r.Constraint = c
	r.PermittedKind = permitted
	r.Start = s.clock()
	r.ValidYear = year
	m, k := parent.Issue(r)

	if k != nil {
		return nil, k
	}

	return s.save(x, m, kind, b.Name, constant.RootAuthority, "")
}
