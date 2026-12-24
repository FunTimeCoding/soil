package unit

import (
	"crypto/x509"
	"encoding/pem"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_filter"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/authority_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/server_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/service_tester"
	"testing"
)

func TestRootValidityRunsOnServiceClock(t *testing.T) {
	root, e := service_tester.New(
		t,
		service_tester.WithClock(clock_tester.Window),
	).
		Chain().
		Authority(t.Context(), constant.RootAuthority)
	assert.NoError(t, e)
	assert.True(
		t,
		root.Start.Equal(clock_tester.Window().Add(-constant.ClockSkew)),
	)
}

func TestIntermediateValidityRunsOnServiceClock(t *testing.T) {
	v := service_tester.New(t, service_tester.WithClock(clock_tester.Window)).
		Chain()
	f := certificate_filter.New()
	f.Kind(string(constant.KindIntermediate))
	intermediate, e := v.Certificates(t.Context(), f)
	assert.NoError(t, e)
	assert.Count(t, 1, intermediate)
	assert.True(
		t,
		intermediate[0].Start.Equal(
			clock_tester.Window().Add(-constant.ClockSkew),
		),
	)
}

func TestIssuedValidityRunsOnServiceClock(t *testing.T) {
	v := service_tester.New(t, service_tester.WithClock(clock_tester.Window)).
		Chain()
	r, _, e := v.IssueCertificate(
		t.Context(),
		server_tester.LeafBody(
			constant.FixtureCommonName,
			[]string{constant.FixtureHost},
		),
	)
	assert.NoError(t, e)
	assert.True(
		t,
		r.Start.Equal(clock_tester.Window().Add(-constant.ClockSkew)),
	)
}

func TestSignedValidityRunsOnServiceClock(t *testing.T) {
	v := service_tester.New(t, service_tester.WithClock(clock_tester.Window)).
		Chain()
	r, e := v.SignRequest(
		t.Context(),
		&server.SigningRequestBody{
			Authority: constant.FixtureClusterAuthority,
			Kind:      server.LeafKind(constant.KindServer),
			Request: authority_tester.NewSigningRequest(
				constant.FixtureRequestHost,
			),
		},
	)
	assert.NoError(t, e)
	assert.True(
		t,
		r.Start.Equal(clock_tester.Window().Add(-constant.ClockSkew)),
	)
}

func TestRevokeStampRunsOnServiceClock(t *testing.T) {
	v := service_tester.New(t, service_tester.WithClock(clock_tester.Window)).
		Chain()
	r, _, e := v.IssueCertificate(
		t.Context(),
		server_tester.LeafBody(
			constant.FixtureCommonName,
			[]string{constant.FixtureHost},
		),
	)
	assert.NoError(t, e)
	revoked, f := v.Revoke(t.Context(), r.Serial)
	assert.NoError(t, f)
	assert.FatalNotNil(t, revoked.Revoked)
	assert.True(t, revoked.Revoked.Equal(clock_tester.Window()))
}

func TestRevocationListRunsOnServiceClock(t *testing.T) {
	v := service_tester.New(t, service_tester.WithClock(clock_tester.Window)).
		Chain()
	b, e := v.RevocationList(t.Context(), constant.FixtureClusterAuthority)
	assert.NoError(t, e)
	block, _ := pem.Decode(b)
	list, f := x509.ParseRevocationList(block.Bytes)
	assert.NoError(t, f)
	assert.True(t, list.ThisUpdate.Equal(clock_tester.Window()))
}

func TestPublishStampRunsOnServiceClock(t *testing.T) {
	v := service_tester.New(t, service_tester.WithClock(clock_tester.Window)).
		Chain()
	_, _, e := v.Publish(t.Context())
	assert.NoError(t, e)
	published, f := v.Certificates(t.Context(), certificate_filter.New())
	assert.NoError(t, f)
	assert.Count(t, 2, published)

	for _, r := range published {
		assert.FatalNotNil(t, r.Published)
		assert.True(t, r.Published.Equal(clock_tester.Window()))
	}
}
