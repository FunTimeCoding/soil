package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/name_constraint"
)

func (s *Service) RequestAuthority(
	x context.Context,
	b *server.AuthorityRequestBody,
) (*authority_request.Request, error) {
	if b.Name == "" {
		return nil, validation.New(constant.FieldRequired, constant.NameLabel)
	}

	if b.Name == constant.RootAuthority {
		return nil, validation.New(constant.RequestNameRoot)
	}

	root, e := s.store.Authority(x, constant.RootAuthority)

	if e != nil {
		return nil, e
	}

	c, f := name_constraint.Parse(b.PermittedDomain, slice(b.PermittedAddress))

	if f != nil {
		return nil, f
	}

	if g := certificate_authority.New(root.Material()).CheckConstraint(
		c,
	); g != nil {
		return nil, g
	}

	kind, h := permittedKind(b.PermittedKind)

	if h != nil {
		return nil, h
	}

	result := authority_request.Stub()
	result.Name = b.Name
	result.PermittedDomain = b.PermittedDomain
	result.PermittedAddress = slice(b.PermittedAddress)
	result.PermittedKind = kindText(kind)
	result.ValidYear = validYear(b.ValidYear, constant.KindIntermediate)
	result.Created = s.clock()

	if s.inVault(b.Name) {
		return s.requestVaultKey(x, b, result)
	}

	if text(b.CommonName) != "" {
		return nil, validation.New(constant.CommonNameGiven)
	}

	q, i := text_armor.DecodeSigningRequest([]byte(text(b.Request)))

	if i != nil {
		return nil, i
	}

	if q.Subject.CommonName == "" {
		return nil, validation.New(
			constant.FieldRequired,
			constant.CommonNameLabel,
		)
	}

	result.CommonName = q.Subject.CommonName
	result.Text = text(b.Request)

	return result, s.store.CreateAuthorityRequest(x, *result)
}
