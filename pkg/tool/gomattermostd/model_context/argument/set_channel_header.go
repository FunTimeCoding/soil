package argument

type SetChannelHeader struct {
	ChannelIdentifier string `json:"channel_id"`
	ChannelName       string `json:"channel_name"`
	Header            string `json:"header"`
}
