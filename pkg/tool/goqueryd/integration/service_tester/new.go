package service_tester

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/ollama"
	"github.com/funtimecoding/soil/pkg/generative/ollama/reachable_skip"
	queryd "github.com/funtimecoding/soil/pkg/tool/goqueryd/face"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/shared_reranker"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	reachable_skip.Skip(t)

	return &Tester{
		t: t,
		Service: service_tester.New(
			t,
			service_tester.WithEmbedder(
				func() face.ReachableEmbedder { return ollama.NewEnvironment() },
			),
			service_tester.WithReranker(
				func() queryd.Reranker { return shared_reranker.Lease() },
			),
		).Service(),
	}
}
