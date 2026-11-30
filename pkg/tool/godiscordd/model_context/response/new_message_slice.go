package response

import "github.com/funtimecoding/soil/pkg/chat/discord/message"

func NewMessageSlice(v []*message.Message) []*Message {
	result := []*Message{}

	for _, m := range v {
		result = append(result, NewMessage(m))
	}

	return result
}
