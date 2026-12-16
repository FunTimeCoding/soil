package argument

type GetChannelHistory struct {
	ChannelIdentifier string `json:"channel_id"`
	Limit             int    `json:"limit"`
	MaximumAge        string `json:"since"`
}
