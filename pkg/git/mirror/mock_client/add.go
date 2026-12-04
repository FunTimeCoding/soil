package mock_client

import (
	"crypto/sha256"
	"fmt"
)

func (c *Client) add(
	files map[string]string,
	parents []string,
	local bool,
) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%d", len(c.order)))
	result := fmt.Sprintf("%x", sum[:20])
	c.commits[result] = &commit{files: files, parents: parents, local: local}
	c.order = append(c.order, result)

	return result
}
