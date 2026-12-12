package alert_check

import (
	"context"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/alert_check/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func printRules(
	x context.Context,
	o *option.Alert,
	c face.Client,
	t *terminal.Terminal,
) {
	p := &client.GetRulesParams{Instance: &o.Instance}

	if o.Firing {
		p.State = new(prometheusConstant.FiringState)
	}

	v, e := c.GetRules(x, p)

	if e != nil {
		t.Exitln(e)

		return
	}

	l := format(o)

	for i := range v.Rules {
		t.Line(ruleLine(&v.Rules[i], l))
	}
}
