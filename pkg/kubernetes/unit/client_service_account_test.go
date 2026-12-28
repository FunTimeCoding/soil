package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"testing"
)

func TestOptionalServiceAccountAbsentOutsideCluster(t *testing.T) {
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	t.Setenv("KUBERNETES_SERVICE_PORT", "")
	c := client.NewOptionalServiceAccount(constant.ServiceAccountCluster)
	assert.Nil(t, c)
	_, typed := c.(*client.Client)
	assert.Boolean(t, false, typed)
}

func TestOptionalServiceAccountWithoutTokenPanics(t *testing.T) {
	t.Setenv("KUBERNETES_SERVICE_HOST", "alfa.example")
	t.Setenv("KUBERNETES_SERVICE_PORT", "443")
	assert.PanicContains(
		t,
		"serviceaccount/token",
		func() {
			client.NewOptionalServiceAccount(constant.ServiceAccountCluster)
		},
	)
}
