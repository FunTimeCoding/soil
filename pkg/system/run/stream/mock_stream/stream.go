package mock_stream

import (
	"github.com/funtimecoding/soil/pkg/failure"
	"io"
	"sync"
)

type Stream struct {
	mutex    sync.Mutex
	reader   *io.PipeReader
	writer   *io.PipeWriter
	ending   error
	killed   int
	failures *failure.Failure
}
