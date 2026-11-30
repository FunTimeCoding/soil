package argument

type PostMessage struct {
	ChannelIdentifier string `json:"channel_id"`
	Message           string `json:"message"`
}
