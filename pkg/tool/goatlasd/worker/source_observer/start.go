package source_observer

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"

func (o *Observer) Start() {
	o.logger.Plain(constant.StartMessage)
	o.clock.Start()
}
