package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/whitelist"
)

func cleanProfile(
	v *whitelist.Service,
	l *logger.Logger,
	r face.Reporter,
) {
	removed, e := v.CleanProfile()

	if e != nil {
		r.CaptureException(e)

		return
	}

	l.Structured(constant.CookiesCleanedEvent, "removed", removed)
}
