package gocertificate

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/console/prompt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate/constant"
	gocertificatedConstant "github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/face"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/distinguished_name"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/name_constraint"
	"io"
	"time"
)

func makeRoot(
	x context.Context,
	c face.Client,
	output io.WriteCloser,
	open func() (*prompt.Prompt, error),
	name *distinguished_name.Name,
	domain []string,
	year int,
	now time.Time,
) error {
	if interactive(output) {
		return validation.New(constant.KeyShown)
	}

	p, e := open()

	if e != nil {
		return e
	}

	defer p.Close()
	live, f := c.Authority(x, gocertificatedConstant.RootAuthority)

	if f == nil {
		return validation.New(
			constant.RootLive,
			c.Address(),
			day(live.NotAfter),
		)
	}

	if !not_found.Is(f) {
		return f
	}

	constraint, g := name_constraint.Parse(domain, nil)

	if g != nil {
		return g
	}

	root, h := certificate_authority.NewRoot(name, constraint, year, now)

	if h != nil {
		return h
	}

	m := root.Material()

	if _, i := output.Write(text_armor.MarshalKey(m.Key)); i != nil {
		return i
	}

	errors.PanicClose(output)
	p.Line("Root      %q", m.Certificate.Subject.String())
	p.Line("Limited   %q", m.Certificate.PermittedDNSDomains)
	p.Line("Until     %s", day(m.Certificate.NotAfter))
	p.Line("Register  %s", c.Address())
	p.Line("The key is on standard output, and nowhere else.")

	if !p.Confirm("Is the key stored?") {
		return validation.New(constant.RootUnstored)
	}

	if _, i := c.RegisterRoot(
		x,
		string(text_armor.MarshalCertificate(m.Certificate)),
	); i != nil {
		return fmt.Errorf(constant.RootLost, i)
	}

	p.Line("The root is registered.")

	return nil
}
