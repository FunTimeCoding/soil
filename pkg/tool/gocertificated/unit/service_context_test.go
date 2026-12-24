package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/publish_tester"
	"testing"
)

func TestCancelledCallerCreatesNoAuthority(t *testing.T) {
	o := publish_tester.New(t)
	country := constant.FixtureCountry
	province := constant.FixtureProvince
	organization := constant.FixtureOrganization
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := o.Service.CreateAuthority(
		x,
		&server.AuthorityBody{
			Name:         constant.RootAuthority,
			Kind:         server.AuthorityKind(constant.KindRoot),
			CommonName:   constant.FixtureRootCommonName,
			Country:      &country,
			Province:     &province,
			Organization: &organization,
		},
	)
	assert.ErrorIs(t, e, context.Canceled)
	authorities, f := o.Service.Authorities(t.Context())
	assert.NoError(t, f)
	assert.Count(t, 0, authorities)
}
