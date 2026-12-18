package client

func New(key string) *Client {
	return build(key, "")
}
