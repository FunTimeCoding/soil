package unit

import (
	"context"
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
		context.Background(),
		"test",
		"pods",
		"nginx",
		"default",
	)
	assert.FatalOnError(t, e)
	result, f := s.Service().ListResources(
		context.Background(),
		"test",
		request.List{ResourceType: "pods", Namespace: "default"},
	)
	assert.FatalOnError(t, f)
	assert.Count(t, 0, result)
}

func TestDeleteResourceNotFound(t *testing.T) {
	s := service_tester.New(t)
	e := s.Service().DeleteResource(
		context.Background(),
		"test",
		"pods",
		"nonexistent",
		"default",
	)
	assert.Error(t, e)
}
