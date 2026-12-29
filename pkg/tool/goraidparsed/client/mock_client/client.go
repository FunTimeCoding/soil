package mock_client

import (
	"sync"
	"time"
)

type Client struct {
	mutex     sync.Mutex
	Generated [][]string
	Dates     []*time.Time
	Calls     int
	Duration  time.Duration
	Overlap   bool
	running   int
	Failure   error
	Probe     error
	Closed    int
}
