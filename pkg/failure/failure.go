package failure

import "sync"

type Failure struct {
	owner    string
	errors   map[string]error
	held     map[string]chan struct{}
	released map[string]chan struct{}
	mutex    sync.Mutex
}
