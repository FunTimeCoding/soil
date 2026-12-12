package alert_check

import (
	"context"
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/alert_check/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func Check(
	x context.Context,
	o *option.Alert,
	c face.Client,
	t *terminal.Terminal,
) {
	if o.Rules {
		printRules(x, o, c, t)

		return
	}

	v, e := c.GetAlerts(x, parameters(o))

	if e != nil {
		t.Exitln(e)

		return
	}

	if o.Notation {
		printNotation(v.Alerts, o, t)

		return
	}

	r, f := c.GetRules(x, &client.GetRulesParams{Instance: &o.Instance})

	if f != nil {
		t.Exitln(f)

		return
	}

	l := format(o)

	for _, a := range v.Alerts {
		t.Line(line(a, l))

		if n := findRule(r.Rules, a.Name); n != nil {
			t.Line("  Rule:", ruleLine(n, l))
		}
	}

	if !o.All && len(v.Alerts) == 0 {
		t.Line("No relevant", monitorConstant.GoAlert.Plural)
	}
}
