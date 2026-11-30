package discord_server

type refusalPayload struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}
