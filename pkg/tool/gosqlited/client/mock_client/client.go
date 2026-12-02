package mock_client

import "github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"

type Client struct {
	Result    *client.QueryResult
	Execution *client.Execution
	Instances []client.Instance
	Backups   []client.Backup
	Failure   error
	Closed    int
}
