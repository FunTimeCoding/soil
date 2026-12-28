package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/generated/client"
	"io"
)

func (c *Client) PutLogFile(
	_ context.Context,
	name string,
	body io.Reader,
) error {
	size, e := io.Copy(io.Discard, body)

	if e != nil {
		return e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Failure != nil {
		return c.Failure
	}

	c.LogFiles = append(c.LogFiles, client.LogFile{Name: name, Size: size})

	return nil
}
