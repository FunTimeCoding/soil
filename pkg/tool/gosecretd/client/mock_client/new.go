package mock_client

func New() *Client {
	result := &Client{Secrets: map[string]map[string]string{}}

	return result
}
