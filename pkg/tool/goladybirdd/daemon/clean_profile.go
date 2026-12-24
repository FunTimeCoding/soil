package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/whitelist"
)

func cleanProfile(
	x context.Context,
	v *whitelist.Service,
	l *logger.Logger,
	r face.Reporter,
) {
	removed, e := v.CleanProfile(x)

	if e != nil {
		r.CaptureException(e)

		return
	}

	l.Structured(constant.CookiesCleanedEvent, "removed", removed)
}
