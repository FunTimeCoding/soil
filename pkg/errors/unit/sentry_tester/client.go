package sentry_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/sentry"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func (o *Tester) Client(server string) *sentry.Client {
	o.t.Helper()
	result := sentry.New(
		locator.NewOrigin(server).Base(constant.Base).Trail(),
		"alfa-token",
	)
	o.t.Cleanup(result.Close)

	return result
}
