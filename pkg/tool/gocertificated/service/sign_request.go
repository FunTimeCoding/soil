package service

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/distinguished_name"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/issue_request"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/material"
)

func (s *Service) SignRequest(
	b *server.SigningRequestBody,
) (*record.Record, error) {
	a, e := s.signingAuthority(b.Authority)

	if e != nil {
		return nil, e
	}

	q, g := text_armor.DecodeSigningRequest([]byte(b.Request))

	if g != nil {
		return nil, g
	}

	n := distinguished_name.Import(q.Subject)
	r := issue_request.New()
	r.Kind = constant.CertificateKind(b.Kind)
	r.Name = n
	r.Host = host(q)
	r.Start = s.clock()
	r.ValidDay = validDay(b.ValidDay)

	if f := checkLeaf(a, b.Authority, r.Kind, r.Host); f != nil {
		return nil, f
	}

	replaces := text(b.Replaces)

	if f := s.checkPredecessor(replaces); f != nil {
		return nil, f
	}

	c, h := a.Sign(r, q.PublicKey)

	if h != nil {
		return nil, h
	}

	return s.save(material.New(c, nil), r.Kind, "", b.Authority, replaces)
}
