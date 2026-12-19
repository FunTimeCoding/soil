package store_tester

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"
)

func (o *Tester) Decided(prompt string) {
	o.t.Helper()
	d := o.Store.PushDecision(
		stringsConstant.LowerAlfa,
		prompt,
		"narrow",
		nil,
		nil,
	)
	o.Store.Decide(
		d.Identifier,
		constant.InputKindChoice,
		constant.InputChannelQueue,
		"narrow",
	)
}
