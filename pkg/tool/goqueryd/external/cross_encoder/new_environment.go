package cross_encoder

import (
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
)

func NewEnvironment() (*Reranker, error) {
	return NewModel(
		Model(environment.Required(constant.RerankModelEnvironment)),
	)
}
