package mock_client

import "github.com/funtimecoding/soil/pkg/tool/godashboardd/generated/client"

type Client struct {
	Statistic client.ConcernStatistic
	Failure   error
	Asked     int
	Closed    int
}
