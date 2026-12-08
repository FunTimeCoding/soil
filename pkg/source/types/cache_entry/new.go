package cache_entry

import "github.com/funtimecoding/soil/pkg/source/index"

func New(
	trees []string,
	generation uint64,
	snapshot *index.Snapshot,
) *Entry {
	return &Entry{Trees: trees, Generation: generation, Snapshot: snapshot}
}
