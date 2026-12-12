package log_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/loki/mock_client"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()

	return &Tester{
		instances: map[string]*mock_client.Client{"alfa": mock_client.New()},
		t:         t,
	}
}
