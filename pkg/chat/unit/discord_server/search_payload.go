package discord_server

type searchPayload struct {
	TotalResults int                 `json:"total_results"`
	Messages     [][]*messagePayload `json:"messages"`
}
