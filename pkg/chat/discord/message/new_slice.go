package message

import (
	"cmp"
	"github.com/disgoorg/disgo/discord"
	"slices"
)

func NewSlice(v []discord.Message) []*Message {
	var result []*Message

	for i := range v {
		result = append(result, New(&v[i]))
	}

	slices.SortStableFunc(
		result,
		func(
			a *Message,
			b *Message,
		) int {
			return cmp.Compare(a.Identifier, b.Identifier)
		},
	)

	return result
}
