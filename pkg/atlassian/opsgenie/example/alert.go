package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/console"
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/tool/common"
)

func Alert(x context.Context) {
	a := argument.NewSimple("opsgenie-alert")
	a.Boolean(argumentConstant.Create, false, "Create alert")
	a.String(argumentConstant.User, "", "User email for alert")
	a.String(argumentConstant.Text, "", "Alert name")
	a.String(argumentConstant.Close, "", "Alert ID")
	a.ParseSimple()
	c := common.Opsgenie()
	defer c.Close()

	if a.GetBoolean(argumentConstant.Create) {
		c.Create(
			x,
			a.GetString(argumentConstant.User),
			a.GetString(argumentConstant.Text),
		)

		return
	}

	if i := a.GetString(argumentConstant.Close); i != "" {
		c.CloseAlert(x, i)

		return
	}

	f := consoleConstant.ExtendedColorFormat.Copy()
	alerts := c.Open(x)

	for _, a := range alerts {
		console.Line(a.Format(f))
	}

	if len(alerts) == 0 {
		console.Line("No relevant alerts")
	}
}
