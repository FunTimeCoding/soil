package log_check

import (
	"cmp"
	"context"
	"github.com/funtimecoding/soil/pkg/console/status"
	statusOption "github.com/funtimecoding/soil/pkg/console/status/option"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/log_check/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"slices"
)

func printOverview(
	x context.Context,
	o *option.Log,
	c face.Client,
	t *terminal.Terminal,
	f *statusOption.Format,
) {
	r, e := c.GetLogMetric(
		x,
		&client.GetLogMetricParams{
			Instance: &o.Instance,
			Query:    countQuery(o.Containers, o.MaximumAge),
		},
	)

	if e != nil {
		t.Exitln(e)

		return
	}

	slices.SortFunc(
		r.Samples,
		func(a, b client.LogSample) int {
			return cmp.Compare(
				a.Labels[prometheusConstant.NamespaceLabel],
				b.Labels[prometheusConstant.NamespaceLabel],
			)
		},
	)

	for _, name := range o.Containers {
		found := false

		for _, v := range r.Samples {
			if v.Labels[prometheusConstant.ContainerLabel] != name {
				continue
			}

			found = true
			line, g := row(x, o, c, f, v)

			if g != nil {
				t.Exitln(g)

				return
			}

			t.Line(line)
		}

		if !found {
			t.Line(status.New(f).String(name).Integer(0).Format())
		}
	}
}
