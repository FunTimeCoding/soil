package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (o *Tester) SendImmediate(
	name string,
	to string,
	body string,
) {
	_, e := o.Message.Send(
		o.t.Context(),
		name,
		addressed(to),
		body,
		constant.DeliveryImmediate,
	)
	assert.NoError(o.t, e)
}
