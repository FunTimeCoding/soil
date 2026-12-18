package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/console"
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/tool/common"
)

func AddResponder(x context.Context) {
	a := argument.NewSimple("add-responder")
	a.ParseSimple()
	r := a.RequiredPositional(0, "RESPONDER_NAME")
	c := common.Opsgenie()
	defer c.Close()
	f := consoleConstant.ExtendedColorFormat.Copy()

	for _, a := range c.Open(x) {
		console.Line(a.Format(f))

		if false {
			c.AddResponderUser(x, a, r)
		}

		if true {
			break
		}
	}
}
