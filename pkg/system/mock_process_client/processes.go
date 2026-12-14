package mock_process_client

import "github.com/funtimecoding/soil/pkg/system/types/process_entry"

func (c *Client) Processes() []*process_entry.Entry {
	return c.entries
}
