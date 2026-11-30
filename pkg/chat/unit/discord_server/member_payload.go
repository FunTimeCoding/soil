package discord_server

type memberPayload struct {
	User *userPayload `json:"user"`
}
