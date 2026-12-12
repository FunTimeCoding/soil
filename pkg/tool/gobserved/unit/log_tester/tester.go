package log_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/loki/mock_client"
	"testing"
)

type Tester struct {
	instances map[string]*mock_client.Client
	t         *testing.T
}
