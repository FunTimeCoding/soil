package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/message"
)

func (o *Tester) ReadMessages(identifiers ...uint) []*message.Message {
	result, e := o.Message.ReadMessages(o.t.Context(), identifiers)
	assert.NoError(o.t, e)

	return result
}
