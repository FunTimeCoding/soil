package mock_worker

func (w *MockWorker) Close() {
	*w.Log = append(*w.Log, w.stop)
}
