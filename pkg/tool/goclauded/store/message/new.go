package message

func New(
	sender string,
	recipient string,
	body string,
) *Message {
	return &Message{Sender: sender, Recipient: recipient, Body: body}
}
