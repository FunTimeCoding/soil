package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/mock_client"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/gateway_listener"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/gateway_route"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/collector_tester"
	"testing"
)

func TestListenerNamesCertificateFillingItsSecret(t *testing.T) {
	f := mock_client.New()
	f.ListenerList = []*gateway_listener.Listener{
		gateway_listener.New("edge", "alfa", "bravo", "bravo.example", 8443).
			WithSecret("edge", "bravo-secret"),
	}
	f.AddServedCertificate("work", "other", "bravo-secret", "bravo.example")
	f.AddServedCertificate("edge", "bravo", "bravo-secret", "bravo.example")
	v := collector_tester.New(t).CollectListeners(f)
	assert.Count(t, 1, v)
	assert.String(t, "gateway", v[0].Source)
	assert.String(t, "bravo.example", v[0].Target)
	assert.Integer(t, 8443, v[0].Port)
	assert.String(t, "edge", v[0].CertificateNamespace)
	assert.String(t, "bravo", v[0].Certificate)
}

func TestPassthroughListenerNamesCertificateOfItsHost(t *testing.T) {
	f := mock_client.New()
	f.ListenerList = []*gateway_listener.Listener{
		gateway_listener.New("edge", "alfa", "delta", "delta.example", 443),
		gateway_listener.New("edge", "alfa", "tango", "tango.example", 443),
	}
	f.AddServedCertificate("work", "delta-server", "delta", "delta.example")
	v := collector_tester.New(t).CollectListeners(f)
	assert.Count(t, 2, v)
	assert.String(t, "work", v[0].CertificateNamespace)
	assert.String(t, "delta-server", v[0].Certificate)
	assert.String(t, "tango.example", v[1].Target)
	assert.String(t, "", v[1].Certificate)
}

func TestWildcardListenerDialedAtFirstNameRoutedThroughIt(t *testing.T) {
	f := mock_client.New()
	f.ListenerList = []*gateway_listener.Listener{
		gateway_listener.New("edge", "alfa", "home", "*.home.example", 443),
	}
	f.RouteList = []*gateway_route.Route{
		gateway_route.New("work", "other", "alfa.home.example").
			AddParent("edge", "bravo", ""),
		gateway_route.New("work", "deep", "a.b.home.example").
			AddParent("edge", "alfa", "home"),
		gateway_route.New("work", "wild", "*.home.example").
			AddParent("edge", "alfa", "home"),
		gateway_route.New("work", "uniform", "uniform.home.example").
			AddParent("edge", "alfa", "home"),
		gateway_route.New("work", "tango", "foxtrot.home.example").
			AddParent("edge", "alfa", ""),
	}
	v := collector_tester.New(t).CollectListeners(f)
	assert.Count(t, 1, v)
	assert.String(t, "foxtrot.home.example", v[0].Target)
}

func TestWildcardListenerWithoutRouteLeftOut(t *testing.T) {
	f := mock_client.New()
	f.ListenerList = []*gateway_listener.Listener{
		gateway_listener.New("edge", "alfa", "home", "*.home.example", 443),
	}
	assert.Count(t, 0, collector_tester.New(t).CollectListeners(f))
}

func TestListenersSharingTargetCollapse(t *testing.T) {
	f := mock_client.New()
	f.ListenerList = []*gateway_listener.Listener{
		gateway_listener.New("edge", "alfa", "one", "bravo.example", 443),
		gateway_listener.New("edge", "charlie", "two", "bravo.example", 443),
		gateway_listener.New("edge", "charlie", "far", "bravo.example", 8443),
	}
	assert.Count(t, 2, collector_tester.New(t).CollectListeners(f))
}
