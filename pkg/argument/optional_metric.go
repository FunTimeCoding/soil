package argument

import (
	"github.com/funtimecoding/soil/pkg/argument/constant"
	metricConstant "github.com/funtimecoding/soil/pkg/metric/constant"
	"github.com/funtimecoding/soil/pkg/system/environment"
)

func (i *Instance) OptionalMetric() {
	i.Integer(
		constant.MetricPort,
		environment.FallbackInteger(metricConstant.PortEnvironment, 0),
		metricConstant.OptionalPortUsage,
	)
	i.String(
		constant.MetricBindAddress,
		environment.Fallback(metricConstant.BindEnvironment, ""),
		metricConstant.BindUsage,
	)
}
