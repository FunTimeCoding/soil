package response

type Message struct {
	Identifier string  `json:"id"`
	Channel    string  `json:"channel_id"`
	Author     string  `json:"author"`
	Content    string  `json:"content"`
	Time       string  `json:"time"`
	Reply      *string `json:"reply_to,omitempty"`
}
