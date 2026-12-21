package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/constant"
)

func (o *Tester) Entry(
	title string,
	locator string,
) string {
	o.t.Helper()
	identifier, e := o.service.Create(
		"Root",
		title,
		map[string]string{constant.LocatorKey: locator},
	)
	assert.NoError(o.t, e)

	return identifier
}
