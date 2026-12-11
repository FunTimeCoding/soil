package mock_client

func New() *Client {
	result := &Client{versions: make(map[string][]string)}

	return result
}
