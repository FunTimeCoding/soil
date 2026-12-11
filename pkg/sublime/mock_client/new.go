package mock_client

func New() *Client {
	result := &Client{nextIdentifier: 1}

	return result
}
