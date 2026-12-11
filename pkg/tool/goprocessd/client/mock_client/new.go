package mock_client

func New() *Client {
	result := &Client{Logs: map[string][]string{}, Older: map[string]int{}}

	return result
}
