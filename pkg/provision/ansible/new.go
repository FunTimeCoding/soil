package ansible

func New(inventory string) *Client {
	return &Client{inventory: inventory}
}
