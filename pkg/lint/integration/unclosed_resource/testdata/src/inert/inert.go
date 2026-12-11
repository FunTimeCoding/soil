package example

import "sync"

type Recorder struct {
	closed  int
	stopped bool
	calls   []string
	mutex   sync.Mutex
}

func newRecorder() *Recorder {
	return &Recorder{}
}

func (r *Recorder) Close() {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.closed++
	r.stopped = true
	r.calls = append(r.calls, "Close")
}

type Empty struct{}

func newEmpty() *Empty {
	return &Empty{}
}

func (e *Empty) Close() {}

func inspect(...any) {}

func Dropped() {
	r := newRecorder()
	e := newEmpty()
	inspect(r, e)
}
