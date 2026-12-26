package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/gateway_listener"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/client_tester"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/service_tester"
	"testing"
)

func TestRetiredListenerLeavesAtNextCollect(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	v.Kubernetes.ListenerList = []*gateway_listener.Listener{
		gateway_listener.New("edge", "alfa", "bravo", "bravo.example", 443),
		gateway_listener.New("edge", "alfa", "delta", "delta.example", 443),
	}
	_, e := v.Service.Collect(t.Context())
	assert.NoError(t, e)
	v.Kubernetes.ListenerList = v.Kubernetes.ListenerList[1:]
	_, f := v.Service.Collect(t.Context())
	assert.NoError(t, f)
	held, g := v.Service.CertificateEndpoints(t.Context())
	assert.NoError(t, g)
	assert.Count(t, 1, held)
	assert.String(t, "delta.example", held[0].Target)
	v.Kubernetes.ListenerList = nil
	_, h := v.Service.Collect(t.Context())
	assert.NoError(t, h)
	none, i := v.Service.CertificateEndpoints(t.Context())
	assert.NoError(t, i)
	assert.Count(t, 0, none)
}

func TestFailedCollectKeepsCertificateEndpoints(t *testing.T) {
	v := service_tester.New(t)
	v.SeedInventory()
	v.Kubernetes.ListenerList = []*gateway_listener.Listener{
		gateway_listener.New("edge", "alfa", "bravo", "bravo.example", 443),
	}
	_, e := v.Service.Collect(t.Context())
	assert.NoError(t, e)
	v.Kubernetes.Fail(
		v.Kubernetes.GatewayRoutes,
		unexpected.Format("routes refused"),
	)
	_, f := v.Service.Collect(t.Context())
	assert.NoError(t, f)
	held, g := v.Service.CertificateEndpoints(t.Context())
	assert.NoError(t, g)
	assert.Count(t, 1, held)
}

func TestClientListsCertificateEndpoints(t *testing.T) {
	s := base.New(t)
	s.SeedInventory()
	s.Kubernetes.ListenerList = []*gateway_listener.Listener{
		gateway_listener.New("edge", "alfa", "bravo", "bravo.example", 8443).
			WithSecret("edge", "bravo-secret"),
		gateway_listener.New("edge", "alfa", "delta", "delta.example", 443),
	}
	s.Kubernetes.AddServedCertificate(
		"edge",
		"bravo",
		"bravo-secret",
		"bravo.example",
	)
	_, e := s.Service.Collect(t.Context())
	assert.NoError(t, e)
	v, f := client_tester.New(
		t,
		s,
		generativeConstant.ModelContextTestToken,
	).ListCertificateEndpoints(t.Context())
	assert.NoError(t, f)
	assert.Count(t, 2, v)
	assert.String(t, "bravo.example", v[0].Target)
	assert.Integer(t, 8443, v[0].Port)
	assert.String(t, "bravo", *v[0].Certificate)
	assert.String(t, "edge", *v[0].CertificateNamespace)
	assert.Nil(t, v[1].Certificate)
}
