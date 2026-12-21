package host_report

import (
	"fmt"
	provisionConstant "github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/types/host_result"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/external/ansible_event"
)

func result(
	kind string,
	host string,
	o *ansible_event.Outcome,
) *host_result.Result {
	switch kind {
	case constant.EventRunnerUnreachable:
		return host_result.New(
			host,
			provisionConstant.HostUnreachable,
			o.ReturnCode,
			o.Stdout,
			fmt.Sprint(o.Message),
		)
	case constant.EventRunnerFailed:
		if !o.Ignored {
			return host_result.New(
				host,
				provisionConstant.StoreStatusError,
				o.ReturnCode,
				o.Stdout,
				o.Stderr,
			)
		}
	}

	return host_result.New(
		host,
		provisionConstant.StoreStatusSuccess,
		o.ReturnCode,
		o.Stdout,
		o.Stderr,
	)
}
