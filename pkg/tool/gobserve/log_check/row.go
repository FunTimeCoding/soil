package log_check

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console/status"
	statusOption "github.com/funtimecoding/soil/pkg/console/status/option"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/log_check/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"strconv"
)

func row(
	x context.Context,
	o *option.Log,
	c face.Client,
	f *statusOption.Format,
	v client.LogSample,
) (string, error) {
	container := v.Labels[prometheusConstant.ContainerLabel]
	namespace := v.Labels[prometheusConstant.NamespaceLabel]
	count, e := strconv.ParseFloat(v.Value, 64)

	if e != nil {
		return "", e
	}

	at, g := latest(x, o, c, container, namespace)

	if g != nil {
		return "", g
	}

	s := status.New(f).String(formatContainer(container, int(count), f)).
		String(namespace).
		Integer(int(count))

	if !at.IsZero() {
		s.String(at.Format(timeConstant.DateMinute))
	}

	return s.Format(), nil
}
