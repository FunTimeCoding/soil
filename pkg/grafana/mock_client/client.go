package mock_client

import (
	"github.com/funtimecoding/soil/pkg/failure"
	"github.com/funtimecoding/soil/pkg/grafana/datasource"
	"sync"
)

type Client struct {
	failures    *failure.Failure
	mutex       sync.Mutex
	dashboards  map[string]map[string]any
	editors     map[string]string
	deleted     []string
	datasources []*datasource.Datasource
	home        string
}
