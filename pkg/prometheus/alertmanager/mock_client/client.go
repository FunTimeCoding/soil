package mock_client

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	"github.com/prometheus/alertmanager/pkg/labels"
	"time"
)

type Client struct {
	alerts    []*alert.Alert
	failure   error
	Closed    int
	Authors   []string
	Silenced  []string
	Narrowed  []labels.Matchers
	Comments  []string
	Durations []time.Duration
	Deleted   []string
	Seeded    []*silence.Silence
}
