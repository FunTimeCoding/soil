package mock_client

func New() *Client {
	return &Client{commits: map[string]*commit{}}
}
