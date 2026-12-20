package mock_worker

import "context"

func (w *MockWorker) Start(x context.Context) {
	*w.Log = append(*w.Log, w.start)
}
