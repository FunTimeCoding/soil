package reachable_skip

import "sync"

type reachability struct {
	probed    sync.Once
	reachable bool
}
