package mock_client

import "github.com/funtimecoding/soil/pkg/tool/gografanad/generated/client"

type Client struct {
	Failure    error
	Dashboards []client.Dashboard
	Asked      []string
	Closed     int
}
