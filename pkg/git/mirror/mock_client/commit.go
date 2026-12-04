package mock_client

type commit struct {
	files   map[string]string
	parents []string
	local   bool
}
