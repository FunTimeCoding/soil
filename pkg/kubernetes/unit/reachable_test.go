package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/unit/refusing_clientset"
	kubernetes "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/fake"
	"testing"
)

func TestAnsweringClusterIsReachable(t *testing.T) {
	assert.FatalOnError(
		t,
		client.FromInterface(
			fake.NewClientset(),
			constant.ServiceAccountCluster,
		).
			Reachable(t.Context()),
	)
}

func TestRefusedVersionIsForbidden(t *testing.T) {
	e := refusing_clientset.New(
		kubernetes.NewForbidden(
			schema.GroupResource{Resource: "version"},
			"",
			errors.New("no permission"),
		),
	).Reachable(t.Context())
	assert.True(t, forbidden.Is(e))
}
