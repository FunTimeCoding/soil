package mock_client

import "github.com/funtimecoding/soil/pkg/failure"

type Client struct {
	calls    []string
	failures *failure.Failure
	Failure  error
	Closed   int
}
