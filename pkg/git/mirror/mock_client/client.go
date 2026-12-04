package mock_client

type Client struct {
	commits map[string]*commit
	order   []string
	head    string
	branch  string
	Failure error
	Refusal error
	Syncs   int
	Fetches int
}
