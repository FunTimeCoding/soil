package source_observer

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"

func (o *Observer) Close() {
	o.clock.Close()
	o.logger.Plain(constant.StopMessage)
}
