package cross_service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"
)

func (o *Tester) DecideOne(session string) {
	o.t.Helper()
	d, e := o.Service.PushDecision(
		session,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.FatalOnError(o.t, e)
	o.Service.Decide(d.Identifier, constant.InputKindChoice, "narrow")
}
