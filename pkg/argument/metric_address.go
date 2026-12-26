package argument

import (
	"github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/integers"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (i *Instance) MetricAddress() string {
	if i.GetInteger(constant.MetricPort) == 0 {
		return ""
	}

	return join.Empty(
		i.GetString(constant.MetricBindAddress),
		stringsConstant.Colon,
		integers.Format(i.GetInteger(constant.MetricPort)),
	)
}
