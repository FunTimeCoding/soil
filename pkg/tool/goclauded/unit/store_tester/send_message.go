package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/message"
)

func (o *Tester) SendMessage(
	sender string,
	recipient string,
	body string,
) *message.Message {
	result, e := o.Store.SendMessage(
		o.t.Context(),
		sender,
		recipient,
		body,
		nil,
	)
	assert.NoError(o.t, e)

	return result
}
