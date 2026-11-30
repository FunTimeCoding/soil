package argument

type AddReaction struct {
	ChannelIdentifier string `json:"channel_id"`
	MessageIdentifier string `json:"message_id"`
	Emoji             string `json:"emoji"`
}
