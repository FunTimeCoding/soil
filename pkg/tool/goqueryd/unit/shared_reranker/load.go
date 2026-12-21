package shared_reranker

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/external/cross_encoder"
)

func load() *cross_encoder.Reranker {
	result, e := cross_encoder.NewEnvironment()
	errors.Panic(e)
	loaded.Store(true)

	return result
}
