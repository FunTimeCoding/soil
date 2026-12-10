package mock_client

import "github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"

type Client struct {
	Failure    error
	Dashboards []client.Dashboard
	Asked      []string
	Instances  []string
	Closed     int
}
