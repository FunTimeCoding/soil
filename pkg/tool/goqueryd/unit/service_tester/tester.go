package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/external/cross_encoder/mock_reranker"
	queryd "github.com/funtimecoding/soil/pkg/tool/goqueryd/face"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/option"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/service"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/mock_embedder"
	"testing"
)

type Tester struct {
	Embedder   *mock_embedder.Embedder
	Reranker   *mock_reranker.Reranker
	Counter    *mock_reranker.Reranker
	Reporter   *memory.Memory
	Path       string
	EmbedModel string
	embedder   func() face.ReachableEmbedder
	reranker   func() queryd.Reranker
	counter    func() queryd.EmbedCounter
	option     *option.Query
	service    *service.Service
	daemon     *daemon.Daemon
	served     *model_context_server.Server
	t          *testing.T
}
