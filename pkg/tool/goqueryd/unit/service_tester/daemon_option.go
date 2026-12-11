package service_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/option"
)

func (o *Tester) daemonOption() *option.Query {
	result := option.New()
	result.LitePath = o.Path
	result.EmbedTarget = constant.FixtureEmbedTarget
	result.EmbedModel = o.EmbedModel
	result.Embedder = o.embedder
	result.Reranker = o.reranker
	result.EmbedCounter = o.counter

	return result
}
