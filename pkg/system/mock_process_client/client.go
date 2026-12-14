package mock_process_client

import "github.com/funtimecoding/soil/pkg/system/types/process_entry"

type Client struct {
	entries []*process_entry.Entry
}
