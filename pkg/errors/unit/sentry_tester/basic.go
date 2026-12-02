package sentry_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func (o *Tester) Basic(server string) *basic.Client {
	o.t.Helper()
	result := basic.New(
		locator.NewOrigin(server).Base(constant.Base).Trail(),
		"alfa-token",
	)
	o.t.Cleanup(result.Close)

	return result
}
