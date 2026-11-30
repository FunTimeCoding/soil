package mock_client

import "github.com/funtimecoding/soil/pkg/tool/gocredentiald/generated/client"

type Client struct {
	HostEntries map[string][]client.Entry
	Passwords   map[string]string
	Failure     error
	Closed      int
}
