package key_request

func New(
	text string,
	key string,
) *Request {
	return &Request{Text: text, Key: key}
}
