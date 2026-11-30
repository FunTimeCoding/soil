package service_tester

import (
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
)

func (o *Tester) Message(
	context string,
	text string,
) *message.Reply {
	return message.NewEvent(
		browserConstant.LadybirdMessageEvent,
		notation.Encode(
			map[string]any{
				"channel": constant.CredentialChannel,
				"data": map[string]any{
					"type":  browserConstant.LadybirdStringValue,
					"value": text,
				},
				"source": map[string]any{"context": context},
			},
			false,
		),
	)
}
