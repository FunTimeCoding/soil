package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/endpoint_server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/service_tester"
	"testing"
)

func TestCheckCertificateTransportChainVerifiedAndMatched(t *testing.T) {
	v, c := service_tester.New(t).Served()
	s := endpoint_server.New(t, c, "", "")
	r, e := v.CheckCertificate(
		t.Context(),
		"127.0.0.1",
		s.Port(),
		constant.FixtureLocalHost,
		"",
	)
	assert.NoError(t, e)
	assert.String(t, "", r.Failure)
	assert.Count(t, 2, r.Chain)
	assert.Strings(t, []string{"service.local"}, r.Chain[0].Host)
	assert.False(t, r.Chain[0].Authority)
	assert.True(t, r.Chain[1].Authority)
	assert.Strings(t, []string{"server"}, r.Chain[0].ExtendedKeyUsage)
	assert.True(t, r.InternalVerified)
	assert.String(t, "", r.InternalFailure)
	assert.False(t, r.PublicVerified)
	assert.FatalNotNil(t, r.Record)
	assert.String(t, r.Chain[0].Serial, r.Record.Serial)
	assert.String(t, "server", r.Record.Kind)
	assert.String(t, "cluster", r.Record.Issuer)
}

func TestCheckCertificateMailUpgradeRead(t *testing.T) {
	v, c := service_tester.New(t).Served()
	s := endpoint_server.New(t, c, constant.UpgradeMail, "")
	r, e := v.CheckCertificate(
		t.Context(),
		"127.0.0.1",
		s.Port(),
		constant.FixtureLocalHost,
		constant.UpgradeMail,
	)
	assert.NoError(t, e)
	assert.String(t, "", r.Failure)
	assert.True(t, r.InternalVerified)
	assert.String(t, "smtp", r.Upgrade)
}

func TestCheckCertificateDatabaseUpgradeRead(t *testing.T) {
	v, c := service_tester.New(t).Served()
	s := endpoint_server.New(t, c, constant.UpgradeDatabase, "")
	r, e := v.CheckCertificate(
		t.Context(),
		"127.0.0.1",
		s.Port(),
		constant.FixtureLocalHost,
		constant.UpgradeDatabase,
	)
	assert.NoError(t, e)
	assert.String(t, "", r.Failure)
	assert.True(t, r.InternalVerified)
}

func TestCheckCertificateMailOfferMissingFailure(t *testing.T) {
	v, c := service_tester.New(t).Served()
	s := endpoint_server.New(
		t,
		c,
		constant.UpgradeMail,
		constant.FixtureRefusalOffer,
	)
	r, e := v.CheckCertificate(
		t.Context(),
		"127.0.0.1",
		s.Port(),
		constant.FixtureLocalHost,
		constant.UpgradeMail,
	)
	assert.NoError(t, e)
	assert.String(t, "mail server offers no STARTTLS", r.Failure)
	assert.Count(t, 0, r.Chain)
}

func TestCheckCertificateMailUpgradeRefusedFailure(t *testing.T) {
	v, c := service_tester.New(t).Served()
	s := endpoint_server.New(
		t,
		c,
		constant.UpgradeMail,
		constant.FixtureRefusalAnswer,
	)
	r, e := v.CheckCertificate(
		t.Context(),
		"127.0.0.1",
		s.Port(),
		constant.FixtureLocalHost,
		constant.UpgradeMail,
	)
	assert.NoError(t, e)
	assert.String(
		t,
		`mail server answered "454 TLS not available" where 220 was expected`,
		r.Failure,
	)
}

func TestCheckCertificateDatabaseRefusalFailure(t *testing.T) {
	v, c := service_tester.New(t).Served()
	s := endpoint_server.New(
		t,
		c,
		constant.UpgradeDatabase,
		constant.FixtureRefusalAnswer,
	)
	r, e := v.CheckCertificate(
		t.Context(),
		"127.0.0.1",
		s.Port(),
		constant.FixtureLocalHost,
		constant.UpgradeDatabase,
	)
	assert.NoError(t, e)
	assert.String(t, `database server refused TLS, answering "N"`, r.Failure)
}

func TestCheckCertificateForeignNameUnverified(t *testing.T) {
	v, c := service_tester.New(t).Served()
	s := endpoint_server.New(t, c, "", "")
	r, e := v.CheckCertificate(
		t.Context(),
		"127.0.0.1",
		s.Port(),
		constant.FixtureForeignDomain,
		"",
	)
	assert.NoError(t, e)
	assert.False(t, r.InternalVerified)
	assert.StringContains(t, "service.example.net", r.InternalFailure)
	assert.FatalNotNil(t, r.Record)
}

func TestCheckCertificateUnknownUpgradeRefused(t *testing.T) {
	v, _ := service_tester.New(t).Served()
	_, e := v.CheckCertificate(t.Context(), "127.0.0.1", 443, "", "imap")
	assert.True(t, validation.Is(e))
}

func TestCheckCertificatePortInvalidRefused(t *testing.T) {
	v, _ := service_tester.New(t).Served()
	_, e := v.CheckCertificate(t.Context(), "127.0.0.1", 0, "", "")
	assert.True(t, validation.Is(e))
}

func TestCheckCertificateLeafAloneUnverified(t *testing.T) {
	v, c := service_tester.New(t).Served()
	c.Certificate = c.Certificate[:1]
	s := endpoint_server.New(t, c, "", "")
	r, e := v.CheckCertificate(
		t.Context(),
		"127.0.0.1",
		s.Port(),
		constant.FixtureLocalHost,
		"",
	)
	assert.NoError(t, e)
	assert.Count(t, 1, r.Chain)
	assert.False(t, r.InternalVerified)
	assert.StringContains(t, "unknown authority", r.InternalFailure)
	assert.FatalNotNil(t, r.Record)
}
