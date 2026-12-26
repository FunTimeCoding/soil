package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/unit/gateway_tester"
	"testing"
)

func TestGatewayListenersCarryNamePortAndSecret(t *testing.T) {
	v, e := gateway_tester.New(t).
		Add(constant.GatewayGVR, constant.FixtureGateway).
		Client.
		GatewayListeners(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 3, v)
	assert.String(t, "edge", v[0].Namespace)
	assert.String(t, "alfa", v[0].Gateway)
	assert.String(t, "bravo", v[0].Name)
	assert.String(t, "bravo.example", v[0].Host)
	assert.Integer(t, 8443, v[0].Port)
	assert.String(t, "edge", v[0].SecretNamespace)
	assert.String(t, "bravo-secret", v[0].Secret)
	assert.String(t, "vault", v[1].SecretNamespace)
	assert.String(t, "delta.example", v[2].Host)
	assert.String(t, "", v[2].Secret)
}

func TestGatewayRouteAttachedToNamedListenerOnly(t *testing.T) {
	v, e := gateway_tester.New(t).
		Add(constant.GatewayRouteGVR, constant.FixtureGatewayRoute).
		Client.
		GatewayRoutes(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, v)
	assert.Strings(t, []string{"echo.charlie.example"}, v[0].Hosts)
	assert.True(t, v[0].Attached("edge", "alfa", "charlie"))
	assert.False(t, v[0].Attached("edge", "alfa", "bravo"))
	assert.True(t, v[0].Attached("work", "local", "any"))
	assert.False(t, v[0].Attached("edge", "local", "any"))
}

func TestCertificateCarriesSecretAndHosts(t *testing.T) {
	v, e := gateway_tester.New(t).
		Add(constant.CertificateGVR, constant.FixtureServedCertificate).
		Client.
		Certificates(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, v)
	assert.String(t, "bravo-secret", v[0].Secret)
	assert.Strings(t, []string{"bravo.example"}, v[0].Hosts)
}
