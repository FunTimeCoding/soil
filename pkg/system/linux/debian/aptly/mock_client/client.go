package mock_client

type Client struct {
	versions map[string][]string
	uploaded []string
	fail     error
	Closed   int
}
