package cache_entry

import "github.com/funtimecoding/soil/pkg/source/index"

type Entry struct {
	Trees      []string
	Generation uint64
	Snapshot   *index.Snapshot
}
