package mock_client

import (
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"github.com/funtimecoding/soil/pkg/prometheus/types/selector"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"testing"
)

func New(t *testing.T) *Client {
	t.Helper()
	result := &Client{
		results:  make(map[string]*query_result.Result),
		floats:   make(map[string]float64),
		failures: make(map[string]error),
		selected: make(map[string][]*selector.Selector),
		metadata: make(map[string][]v1.Metadata),
	}
	t.Cleanup(result.Close)

	return result
}
