package mock_client

import (
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic/query_result"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
)

type Client struct {
	Messages []*message.Message
	answers  map[string][]*message.Message
	Result   *query_result.Result
	Names    []string
	Series   []map[string]string
	Asked    []string
	Limits   []int
	Failure  error
	Closed   int
}
