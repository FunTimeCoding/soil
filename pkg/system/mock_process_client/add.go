package mock_process_client

import "github.com/funtimecoding/soil/pkg/system/types/process_entry"

func (c *Client) Add(e *process_entry.Entry) {
	c.entries = append(c.entries, e)
}
