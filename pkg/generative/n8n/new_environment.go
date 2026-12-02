package n8n

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func NewEnvironment() *Client {
	return New(
		locator.New(
			environment.Required(constant.N8nHostEnvironment),
		).Base(constant.N8nBase),
		environment.Required(constant.N8nTokenEnvironment),
	)
}
