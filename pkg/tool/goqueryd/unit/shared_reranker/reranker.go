package shared_reranker

import "github.com/funtimecoding/soil/pkg/tool/goqueryd/external/cross_encoder"

type Reranker struct {
	reranker *cross_encoder.Reranker
}
