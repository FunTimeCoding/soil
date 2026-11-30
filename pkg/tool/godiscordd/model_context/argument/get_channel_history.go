package argument

type GetChannelHistory struct {
	ChannelIdentifier string `json:"channel_id"`
	Limit             int    `json:"limit"`
	Since             string `json:"since"`
}
