package gocertificate

import (
	"context"
	"crypto"
	gocertificatedConstant "github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/face"
	"time"
)

func rootAuthority(
	x context.Context,
	c face.Client,
	k crypto.Signer,
	now time.Time,
) (*certificate_authority.Authority, error) {
	live, e := c.Authority(x, gocertificatedConstant.RootAuthority)

	if e != nil {
		return nil, e
	}

	certificate, f := text_armor.ParseCertificate([]byte(live.Certificate))

	if f != nil {
		return nil, f
	}

	root, g := certificate_authority.ImportRoot(certificate, now)

	if g != nil {
		return nil, g
	}

	return root.AddKey(k)
}
