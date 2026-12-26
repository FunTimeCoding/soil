package pulse

func New(
	sessionIdentifier string,
	sender string,
	body string,
) *Pulse {
	return &Pulse{
		SessionIdentifier: sessionIdentifier,
		Sender:            sender,
		Body:              body,
	}
}
