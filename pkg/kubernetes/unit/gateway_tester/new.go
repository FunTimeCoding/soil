package gateway_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/rest"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	d := fake.NewSimpleDynamicClientWithCustomListKinds(
		runtime.NewScheme(),
		map[schema.GroupVersionResource]string{
			constant.GatewayGVR:      "GatewayList",
			constant.GatewayRouteGVR: "HTTPRouteList",
			constant.CertificateGVR:  "CertificateList",
		},
	)
	c, e := client.New(&rest.Config{}, "", client.WithDynamic(d))
	assert.NoError(t, e)

	return &Tester{Client: c, dynamic: d, t: t}
}
