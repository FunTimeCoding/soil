package chroma

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/integers"
	"github.com/funtimecoding/soil/pkg/system/environment"
)

func NewEnvironment() *Client {
	return New(
		environment.Required(constant.ChromaHostEnvironment),
		integers.MustParse(
			environment.Required(constant.ChromaPortEnvironment),
		),
	)
}
