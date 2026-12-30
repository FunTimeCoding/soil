package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
)

func (s *Service) RegisterRoot(
	x context.Context,
	b *server.RootBody,
) (*record.Record, error) {
	_, e := s.store.Authority(x, constant.RootAuthority)

	if e == nil {
		return nil, conflict.Format(
			constant.AuthorityLive,
			constant.RootAuthority,
		)
	}

	if !not_found.Is(e) {
		return nil, e
	}

	c, f := text_armor.ParseCertificate([]byte(b.Certificate))

	if f != nil {
		return nil, f
	}

	root, g := certificate_authority.ImportRoot(c, s.clock())

	if g != nil {
		return nil, g
	}

	serial := c.SerialNumber.Text(constant.SerialBase)
	_, h := s.store.Certificate(x, serial)

	if h == nil {
		return nil, conflict.Format(constant.SerialRecorded, serial)
	}

	if !not_found.Is(h) {
		return nil, h
	}

	return s.save(
		x,
		root.Material(),
		constant.KindRoot,
		constant.RootAuthority,
		"",
		"",
	)
}
