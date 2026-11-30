package response

func NewMessage() *Message {
	return &Message{Value: NewRemoteValue(), Source: NewSource()}
}
