package run_view

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/types/run_event"
)

func verbose(
	o *run_event.Outcome,
	line string,
) string {
	if !o.Verbose {
		return line
	}

	return fmt.Sprintf(constant.ViewResult, line, indent(clean(o)))
}
