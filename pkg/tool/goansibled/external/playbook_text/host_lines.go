package playbook_text

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/ansible_event"
)

func hostLines(
	kind string,
	host string,
	o *ansible_event.Outcome,
) []string {
	switch kind {
	case constant.EventRunnerSkipped:
		return []string{
			fmt.Sprintf(constant.ViewHost, constant.ViewSkipping, host),
		}
	case constant.EventRunnerUnreachable:
		return []string{
			fmt.Sprintf(constant.ViewUnreached, host, dump(clean(o))),
		}
	case constant.EventRunnerFailed:
		result := itemLines(host, o)
		result = append(
			result,
			fmt.Sprintf(constant.ViewFailed, host, dump(clean(o))),
		)

		if o.Ignored {
			result = append(result, constant.ViewIgnoring)
		}

		return result
	}

	if len(o.Results) > 0 {
		return itemLines(host, o)
	}

	return []string{verbose(o, fmt.Sprintf(constant.ViewHost, word(o), host))}
}
