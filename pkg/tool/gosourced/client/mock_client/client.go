package mock_client

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"
	"sync"
)

type Client struct {
	mutex    sync.Mutex
	Usage    client.Usage
	Callers  client.Callers
	Check    client.CheckResponse
	Diff     client.DiffResponse
	Addition client.AdditionResponse
	Added    []client.AdditionRequest
	Removed  []string
	Asked    []string
	Failure  error
	Probe    error
	Closed   int
}
