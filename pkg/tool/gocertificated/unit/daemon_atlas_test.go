package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/server_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"go.uber.org/goleak"
	"net/http"
	"testing"
)

func TestDaemonWithAtlasLeavesNothingRunning(t *testing.T) {
	a := mock_client.New()
	s := base.New(t).WithAtlas(a)
	before := goleak.IgnoreCurrent()
	d := s.Daemon()
	workers := d.Workers()
	assert.Count(t, 4, workers)

	for _, w := range workers {
		w.Start(t.Context())
	}

	for _, w := range workers {
		w.Close()
	}

	d.Close()
	assert.Integer(t, 1, a.Closed)
	goleak.VerifyNone(t, before)
}

func TestDaemonWithoutAtlasChecksNoEndpoint(t *testing.T) {
	assert.Count(t, 2, base.New(t).Daemon().Workers())
}

func TestAtlasOutageLeavesIssuingServing(t *testing.T) {
	a := mock_client.New()
	a.Failure = outage_tester.RefusedDial()
	s := base.New(t).WithAtlas(a)
	c := s.GeneratedClient()
	server_tester.New(t).PostAuthority(c, server_tester.RootBody())
	server_tester.New(t).PostAuthority(c, server_tester.ClusterBody())
	r := server_tester.New(t).PostCertificate(c)
	assert.Integer(t, http.StatusOK, r.StatusCode())
	assert.Count(t, 0, s.Reporter.Events())
}

func TestAtlasEndpointCarriesItsCertificate(t *testing.T) {
	a := mock_client.New()
	a.CertificateEndpointList = []client.CertificateEndpoint{
		{
			Target:               "alfa.example",
			Port:                 8443,
			Certificate:          new("bravo"),
			CertificateNamespace: new("charlie"),
		},
		{Target: "delta.example", Port: constant.DefaultPort},
	}
	v, e := service_tester.New(t, service_tester.WithAtlas(a)).
		Service().
		Endpoints(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 2, v)
	assert.String(t, "alfa.example", v[0].Target)
	assert.Integer(t, 8443, v[0].Port)
	assert.String(t, "bravo", v[0].Certificate)
	assert.String(t, "charlie", v[0].CertificateNamespace)
	assert.String(t, "", v[1].Certificate)
}
