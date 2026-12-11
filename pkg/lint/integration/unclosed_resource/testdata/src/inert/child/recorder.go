package child

import "sync"

type Recorder struct {
	closed int
	mutex  sync.Mutex
}

func (r *Recorder) Close() {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.closed++
}
