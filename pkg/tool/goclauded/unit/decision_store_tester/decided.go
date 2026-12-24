package decision_store_tester

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (o *Tester) Decided(prompt string) {
	o.t.Helper()
	d := o.PushDecision(stringsConstant.LowerAlfa, prompt, "narrow", nil, nil)
	o.Decide(
		d.Identifier,
		constant.InputKindChoice,
		constant.InputChannelQueue,
		"narrow",
	)
}
