package mock_client

import (
	"github.com/funtimecoding/soil/pkg/git/constant"
	"os"
	"path/filepath"
)

func (c *Client) Export(
	commit string,
	target string,
) (string, error) {
	hash, e := c.resolve(commit)

	if e != nil {
		return "", e
	}

	for name, content := range c.commits[hash].files {
		path := filepath.Join(target, name)

		if f := os.MkdirAll(filepath.Dir(path), 0o700); f != nil {
			return "", f
		}

		if g := os.WriteFile(path, []byte(content), 0o600); g != nil {
			return "", g
		}
	}

	return hash[:constant.HashLength], nil
}
