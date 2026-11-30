package argument

type ReplyToMessage struct {
	ChannelIdentifier string `json:"channel_id"`
	MessageIdentifier string `json:"message_id"`
	Message           string `json:"message"`
}
