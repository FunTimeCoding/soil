package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/strings"
	"github.com/funtimecoding/soil/pkg/tool/common"
)

func Customer() {
	j := common.Jira()
	x := context.Background()
	defer j.Close()
	console.Format("Information: %+v\n", j.MustCustomerInformation(x))

	if false {
		for _, i := range j.MustCustomerIssues(x, true) {
			console.Line(i.Format(consoleConstant.ColorFormat))
		}
	}

	if false {
		desks := j.MustDesks(x)

		for _, e := range desks.Values {
			console.Format("Desk: %+v\n", e)
			types := j.MustRequestTypes(x, strings.MustToInteger(e.ID), 0)

			for _, t := range types.Values {
				console.Format("  Type: %+v\n", t)
			}
		}
	}

	if false {
		i := j.MustCreateCustomerIssue(
			x,
			1,
			4,
			"Test software request",
			"Requesting the software",
		)
		console.Format("Issue: %+v\n", i)
	}
}
