package mock_client

import (
	"github.com/funtimecoding/soil/pkg/failure"
	"time"
)

type Client struct {
	failures   *failure.Failure
	active     bool
	references []time.Time
	snapshots  []time.Time
}
