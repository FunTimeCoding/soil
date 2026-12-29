package mock_client

import (
	"github.com/funtimecoding/soil/pkg/service_concern/concern_report"
	"sync"
)

type Client struct {
	mutex   sync.Mutex
	reports map[string]*concern_report.Report
	Asked   []string
	Closed  int
}
