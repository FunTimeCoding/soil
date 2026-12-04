package mock_client

func (c *Client) ancestors(start string) []string {
	var result []string
	seen := map[string]bool{}
	queue := []string{start}

	for len(queue) > 0 {
		next := queue[0]
		queue = queue[1:]

		if seen[next] || c.commits[next] == nil {
			continue
		}

		seen[next] = true
		result = append(result, next)
		queue = append(queue, c.commits[next].parents...)
	}

	return result
}
