package failing_writer

import (
	"errors"
	"sync"
)

type Writer struct {
	sync.Mutex
}

func (w *Writer) Write([]byte) (int, error) {
	return 0, errors.New("refused")
}
