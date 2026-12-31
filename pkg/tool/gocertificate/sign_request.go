package gocertificate

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console/prompt"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/face"
	"io"
	"time"
)

func signRequest(
	x context.Context,
	c face.Client,
	input io.Reader,
	open func() (*prompt.Prompt, error),
	name string,
	now time.Time,
) error {
	p, e := open()

	if e != nil {
		return e
	}

	defer p.Close()
	k, f := readKey(input)

	if f != nil {
		return f
	}

	root, g := rootAuthority(x, c, k, now)

	if g != nil {
		return g
	}

	q, h := openRequest(x, c, name)

	if h != nil {
		return h
	}

	signed, i := signedCertificate(root, q, now)

	if i != nil {
		return i
	}

	p.Line("Request   %q at %s", q.Name, c.Address())
	p.Line("Name      %q", signed.Subject.String())
	p.Line("Limited   %q", signed.PermittedDNSDomains)
	p.Line("Until     %s", day(signed.NotAfter))
	p.Line("Root      %q", signed.Issuer.String())

	if !p.Confirm("Sign it?") {
		return validation.New(constant.SignDeclined)
	}

	if _, j := c.CompleteAuthority(
		x,
		q.Name,
		string(text_armor.MarshalCertificate(signed)),
	); j != nil {
		return j
	}

	p.Line("%q is signed and in use.", q.Name)

	return nil
}
