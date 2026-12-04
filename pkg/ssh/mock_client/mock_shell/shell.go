package mock_shell

import (
	"io"
	"sync"
)

type Shell struct {
	mutex  sync.Mutex
	output io.Writer
	Sent   [][]byte
	Closed int
}
