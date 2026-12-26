package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/mock_client"
	"github.com/funtimecoding/soil/pkg/kubernetes/cluster_set"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
	"k8s.io/client-go/rest"
	"testing"
)

func TestClientSetAndMockShareFace(t *testing.T) {
	c, e := client.New(
		&rest.Config{Host: constant.FixtureHost},
		constant.ServiceAccountCluster,
	)
	assert.NoError(t, e)
	var s *cluster_set.Set
	faces := []face.KubernetesClient{c, s, mock_client.New()}
	assert.Count(t, 3, faces)
}
