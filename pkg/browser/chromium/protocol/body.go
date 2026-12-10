package protocol

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
)

func (p *Protocol) Body(x context.Context) (string, error) {
	return p.Outer(x, constant.ChromiumBodySelector)
}
