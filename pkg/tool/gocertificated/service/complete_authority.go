package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/material"
)

func (s *Service) CompleteAuthority(
	x context.Context,
	name string,
	certificate string,
) (*record.Record, error) {
	q, e := s.store.AuthorityRequest(x, name)

	if e != nil {
		return nil, e
	}

	root, f := s.store.Authority(x, constant.RootAuthority)

	if f != nil {
		return nil, f
	}

	c, g := text_armor.ParseCertificate([]byte(certificate))

	if g != nil {
		return nil, g
	}

	signed, h := text_armor.DecodeSigningRequest([]byte(q.Text))
	errors.Panic(h)
	r, i := intermediateRequest(q, s.clock())
	errors.Panic(i)

	if j := certificate_authority.New(root.Material()).CheckCompletion(
		c,
		signed,
		r,
	); j != nil {
		return nil, j
	}

	if q.VaultKey != "" {
		if k := s.depositCertificate(x, q, certificate); k != nil {
			return nil, k
		}
	}

	result := record.New(constant.KindIntermediate, name, material.New(c, nil))
	result.Issuer = constant.RootAuthority
	result.VaultKey = q.VaultKey

	return result, s.store.CompleteAuthorityRequest(x, *q, *result, s.clock())
}
