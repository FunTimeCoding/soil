package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/certificate_tester"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/funtimecoding/soil/pkg/web/unit/secure_server"
	"net/http"
	"testing"
)

func TestTrustAcceptsTrustedCertificate(t *testing.T) {
	c := certificate_tester.New(t)
	s := secure_server.New(t, c)
	p := stall_client.New().Trust(c.Roots()).Build()
	t.Cleanup(p.Close)
	r, e := p.ExchangeClient().Get(s.URL)
	assert.NoError(t, e)
	errors.PanicClose(r.Body)
	assert.Integer(t, http.StatusNoContent, r.StatusCode)
}

func TestTrustRefusesOtherCertificate(t *testing.T) {
	s := secure_server.New(t, certificate_tester.New(t))
	p := stall_client.New().Trust(certificate_tester.New(t).Roots()).Build()
	t.Cleanup(p.Close)
	_, e := p.ExchangeClient().Get(s.URL)
	assert.Error(t, e)
}

func TestTrustAcceptsTrustedCertificateInBrowserMode(t *testing.T) {
	c := certificate_tester.New(t)
	s := secure_server.New(t, c)
	p := stall_client.New().Browser().Trust(c.Roots()).Build()
	t.Cleanup(p.Close)
	r, e := p.ExchangeClient().Get(s.URL)
	assert.NoError(t, e)
	errors.PanicClose(r.Body)
	assert.Integer(t, http.StatusNoContent, r.StatusCode)
}

func TestTrustRefusesOtherCertificateInBrowserMode(t *testing.T) {
	s := secure_server.New(t, certificate_tester.New(t))
	p := stall_client.New().
		Browser().
		Trust(certificate_tester.New(t).Roots()).
		Build()
	t.Cleanup(p.Close)
	_, e := p.ExchangeClient().Get(s.URL)
	assert.Error(t, e)
}
