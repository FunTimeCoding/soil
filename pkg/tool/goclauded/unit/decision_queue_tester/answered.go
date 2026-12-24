package decision_queue_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
)

func (o *Tester) Answered(
	callsign string,
	prompt string,
) *decision.Decision {
	o.t.Helper()
	d := o.store.PushDecision(callsign, prompt, "narrow", nil, nil)
	o.store.Decide(
		d.Identifier,
		constant.InputKindChoice,
		constant.InputChannelQueue,
		"narrow",
	)

	return d
}
