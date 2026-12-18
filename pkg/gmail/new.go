package gmail

func New(directory string) *Client {
	return &Client{directory: directory}
}
