package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/request"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/unit/service_tester/pod"
	"testing"
)

func TestDeleteResource(t *testing.T) {
	s := service_tester.New(t)
	s.AddPod(pod.New("default", "nginx", "Running"))
	e := s.Service().DeleteResource(
		t.Context(),
		"test",
		"pods",
		"nginx",
		"default",
	)
	assert.NoError(t, e)
	result, f := s.Service().ListResources(
		t.Context(),
		"test",
		request.List{ResourceType: "pods", Namespace: "default"},
	)
	assert.NoError(t, f)
	assert.Count(t, 0, result)
}

func TestDeleteResourceNotFound(t *testing.T) {
	s := service_tester.New(t)
	e := s.Service().DeleteResource(
		t.Context(),
		"test",
		"pods",
		"nonexistent",
		"default",
	)
	assert.Error(t, e)
}
