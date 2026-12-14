package overview

import (
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"slices"
)

func newest(messages []*message.Message) []*message.Message {
	slices.SortStableFunc(
		messages,
		func(a *message.Message, b *message.Message) int {
			return b.Time.Compare(a.Time)
		},
	)

	return messages
}
