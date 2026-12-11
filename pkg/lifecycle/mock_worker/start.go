package mock_worker

func (w *MockWorker) Start() {
	*w.Log = append(*w.Log, w.start)
}
