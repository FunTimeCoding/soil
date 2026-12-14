package base

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/ollama"
	queryd "github.com/funtimecoding/soil/pkg/tool/goqueryd/face"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/shared_reranker"
	"testing"
)

func New(t *testing.T) *Server {
	t.Helper()
	s := service_tester.New(
		t,
		service_tester.WithEmbedder(
			func() face.ReachableEmbedder { return ollama.NewEnvironment() },
		),
		service_tester.WithReranker(
			func() queryd.Reranker { return shared_reranker.Lease() },
		),
	)

	return &Server{t: t, daemon: s.Daemon(), ContextServer: s.Served()}
}
