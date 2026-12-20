package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/mock_client"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/face"
	"k8s.io/client-go/rest"
	"testing"
)

func TestClientAndItsMockShareFace(t *testing.T) {
	c, e := client.FromConfiguration(
		&rest.Config{Host: "https://kubernetes.test"},
		constant.ServiceAccountCluster,
	)
	assert.FatalOnError(t, e)
	faces := []face.KubernetesClient{c, mock_client.New()}
	assert.Count(t, 2, faces)
}
