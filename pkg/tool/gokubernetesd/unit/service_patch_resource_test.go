package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/request"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/unit/service_tester"
	"k8s.io/apimachinery/pkg/types"
	"testing"
)

func TestPatchResource(t *testing.T) {
	s := service_tester.New(t)
	s.AddDeployment("default", "nginx", 1, 1)
	e := s.Service().PatchResource(
		t.Context(),
		"test",
		request.Patch{
			ResourceType: "deployments",
			Name:         "nginx",
			Namespace:    "default",
			Patch:        `{"metadata":{"labels":{"patched":"true"}}}`,
			Type:         types.MergePatchType,
		},
	)
	assert.NoError(t, e)
	result, f := s.Service().GetResource(
		t.Context(),
		"test",
		request.Get{
			ResourceType: "deployments",
			Name:         "nginx",
			Namespace:    "default",
			Unfiltered:   true,
		},
	)
	assert.NoError(t, f)
	metadata, _ := result.Object["metadata"].(map[string]any)
	labels, _ := metadata["labels"].(map[string]any)
	assert.String(t, "true", labels["patched"].(string))
}
