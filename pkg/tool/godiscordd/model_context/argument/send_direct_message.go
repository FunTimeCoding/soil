package argument

type SendDirectMessage struct {
	UserIdentifier string `json:"user_id"`
	Message        string `json:"message"`
}
