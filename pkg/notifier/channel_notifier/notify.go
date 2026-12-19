package channel_notifier

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/notifier/constant"
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
)

func (n *Notifier) Notify(
	x context.Context,
	f string,
	a ...any,
) {
	if len(a) > 0 {
		f = fmt.Sprintf(f, a...)
	}

	e := n.post(
		context.WithoutCancel(x),
		n.channel,
		key_value.Space(n.prefix, f),
	)

	if e == nil {
		return
	}

	if classify.Reportable(e) {
		n.reporter.CaptureException(e)

		return
	}

	n.logger.Structured(constant.DeferredText, constant.LogError, e.Error())
}
