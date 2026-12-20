package source_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
)

func (o *Observer) Start(x context.Context) {
	o.logger.Plain(constant.StartMessage)
	o.clock.Start(x)
}
