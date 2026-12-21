package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/external/cross_encoder/mock_reranker"
	queryd "github.com/funtimecoding/soil/pkg/tool/goqueryd/face"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/mock_embedder"
	"path/filepath"
	"testing"
)

func New(
	t *testing.T,
	o ...Option,
) *Tester {
	t.Helper()
	m := mock_embedder.New()
	a := mock_reranker.New()
	c := mock_reranker.New()
	result := &Tester{
		Embedder:   m,
		Reranker:   a,
		Counter:    c,
		Reporter:   memory.New(),
		Path:       filepath.Join(t.TempDir(), "goqueryd.db"),
		EmbedModel: constant.NomicEmbedText.Name,
		embedder:   func() face.ReachableEmbedder { return m },
		reranker:   func() queryd.Reranker { return a },
		counter:    func() queryd.EmbedCounter { return c },
		t:          t,
	}

	for _, f := range o {
		f(result)
	}

	result.option = result.daemonOption()
	result.served = model_context_server.New(t, &result.option.Web)

	return result
}
