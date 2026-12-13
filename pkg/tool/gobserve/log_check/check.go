package log_check

import (
	"context"
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/log_check/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
)

func Check(
	x context.Context,
	o *option.Log,
	c face.Client,
	t *terminal.Terminal,
) {
	f := consoleConstant.ColorFormat.Copy()

	if o.Copyable {
		f.Tag(consoleConstant.TagCopyable)
	}

	if o.Container == "" {
		printOverview(x, o, c, t, f)

		return
	}

	v, e := collect(x, o, c)

	if e != nil {
		t.Exitln(e)

		return
	}

	if o.BodyOnly {
		printBody(v, t)

		return
	}

	printLog(v, t, f)
}
