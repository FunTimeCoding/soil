package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/distinguished_name"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/issue_request"
)

func (s *Service) IssueCertificate(
	x context.Context,
	b *server.CertificateBody,
) (*record.Record, string, error) {
	a, e := s.signingAuthority(x, b.Authority)

	if e != nil {
		return nil, "", e
	}

	n := distinguished_name.New()
	n.CommonName = b.CommonName
	r := issue_request.New()
	r.Kind = constant.CertificateKind(b.Kind)
	r.Name = n
	r.Host = slice(b.Host)
	r.Start = s.clock()
	r.ValidDay = validDay(b.ValidDay)

	if f := checkLeaf(a, b.Authority, r.Kind, r.Host); f != nil {
		return nil, "", f
	}

	replaces := text(b.Replaces)

	if f := s.checkPredecessor(x, replaces); f != nil {
		return nil, "", f
	}

	m, h := a.Issue(r)

	if h != nil {
		return nil, "", h
	}

	result, g := s.save(x, m, r.Kind, "", b.Authority, replaces)

	if g != nil {
		return nil, "", g
	}

	return result, string(text_armor.MarshalKey(m.Key)), nil
}
