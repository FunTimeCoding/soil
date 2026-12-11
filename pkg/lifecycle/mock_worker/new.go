package mock_worker

import "fmt"

func New(
	tag string,
	log *[]string,
) *MockWorker {
	return &MockWorker{
		Tag:   tag,
		Log:   log,
		start: fmt.Sprintf("start:%s", tag),
		stop:  fmt.Sprintf("stop:%s", tag),
	}
}
