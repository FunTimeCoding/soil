package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/tool/common"
)

func Silence(x context.Context) {
	f := consoleConstant.ColorFormat.Copy().Tag(consoleConstant.TagState)
	c := common.Alertmanager()
	defer c.Close()

	for _, a := range c.MustSilences(x, true) {
		console.Line(a.Format(f))
	}
}
