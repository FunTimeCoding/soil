package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/authority_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/server_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/service_tester"
	"slices"
	"testing"
)

func TestRenewalNamesItsPredecessorAndLeavesItUnrevoked(t *testing.T) {
	v := service_tester.New(t).Chain()
	b := server_tester.LeafBody(
		constant.FixtureCommonName,
		[]string{constant.FixtureHost},
	)
	predecessor, _, e := v.IssueCertificate(b)
	assert.FatalOnError(t, e)
	b.Replaces = &predecessor.Serial
	successor, _, f := v.IssueCertificate(b)
	assert.FatalOnError(t, f)
	assert.String(t, predecessor.Serial, successor.Replaces)
	kept, g := v.Certificate(predecessor.Serial)
	assert.FatalOnError(t, g)
	assert.Nil(t, kept.Revoked)
}

func TestSignedRenewalNamesItsPredecessor(t *testing.T) {
	v := service_tester.New(t).Chain()
	b := &server.SigningRequestBody{
		Authority: constant.FixtureClusterAuthority,
		Kind:      server.LeafKindServer,
		Request: authority_tester.NewSigningRequest(
			constant.FixtureRequestHost,
		),
	}
	predecessor, e := v.SignRequest(b)
	assert.FatalOnError(t, e)
	b.Replaces = &predecessor.Serial
	successor, f := v.SignRequest(b)
	assert.FatalOnError(t, f)
	assert.String(t, predecessor.Serial, successor.Replaces)
}

func TestRenewalOfUnknownSerialRefused(t *testing.T) {
	b := server_tester.LeafBody(
		constant.FixtureCommonName,
		[]string{constant.FixtureHost},
	)
	unknown := constant.FixtureUnknownSerial
	b.Replaces = &unknown
	_, _, e := service_tester.New(t).Chain().IssueCertificate(b)
	assert.True(t, validation.Is(e))
}

func TestRenewalOfAuthorityRefused(t *testing.T) {
	v := service_tester.New(t).Chain()
	cluster, e := v.Authority(constant.FixtureClusterAuthority)
	assert.FatalOnError(t, e)
	b := server_tester.LeafBody(
		constant.FixtureCommonName,
		[]string{constant.FixtureHost},
	)
	b.Replaces = &cluster.Serial
	_, _, f := v.IssueCertificate(b)
	assert.True(t, validation.Is(f))
}

func TestSecondRenewalOfOneCertificateRefused(t *testing.T) {
	v := service_tester.New(t).Chain()
	b := server_tester.LeafBody(
		constant.FixtureCommonName,
		[]string{constant.FixtureHost},
	)
	predecessor, _, e := v.IssueCertificate(b)
	assert.FatalOnError(t, e)
	b.Replaces = &predecessor.Serial
	_, _, f := v.IssueCertificate(b)
	assert.FatalOnError(t, f)
	_, _, g := v.IssueCertificate(b)
	assert.True(t, validation.Is(g))
}

func TestLiveLeavesOutReplacedAndRevoked(t *testing.T) {
	v := service_tester.New(t).Chain()
	b := server_tester.LeafBody(
		constant.FixtureCommonName,
		[]string{constant.FixtureHost},
	)
	predecessor, _, e := v.IssueCertificate(b)
	assert.FatalOnError(t, e)
	revoked, _, f := v.IssueCertificate(b)
	assert.FatalOnError(t, f)
	_, g := v.Revoke(revoked.Serial)
	assert.FatalOnError(t, g)
	b.Replaces = &predecessor.Serial
	successor, _, h := v.IssueCertificate(b)
	assert.FatalOnError(t, h)
	live, i := v.Live()
	assert.FatalOnError(t, i)
	var serial []string

	for _, r := range live {
		serial = append(serial, r.Serial)
	}

	assert.Count(t, 3, serial)
	assert.True(t, slices.Contains(serial, successor.Serial))
	assert.False(t, slices.Contains(serial, predecessor.Serial))
	assert.False(t, slices.Contains(serial, revoked.Serial))
}
