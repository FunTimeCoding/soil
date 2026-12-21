package playbook_text

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/ansible_event"
)

func verbose(
	o *ansible_event.Outcome,
	line string,
) string {
	if !o.Verbose {
		return line
	}

	return fmt.Sprintf(constant.ViewResult, line, indent(clean(o)))
}
