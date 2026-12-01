package run_view

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/types/run_event"
	"time"
)

func header(
	format string,
	task *run_event.Unit,
	spans map[string]time.Duration,
) string {
	text := fmt.Sprintf(format, task.Name)
	d, okay := spans[task.Identifier]

	if !okay {
		return text
	}

	return fmt.Sprintf(constant.ViewDuration, text, d.Seconds())
}
