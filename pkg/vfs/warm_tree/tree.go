package warm_tree

import (
	"github.com/funtimecoding/soil/pkg/vfs/types/tree_entry"
	"sync"
)

type Tree struct {
	root     string
	lock     sync.Mutex
	entries  map[string]*tree_entry.Entry
	children map[string][]string
	content  map[string][]byte
	observe  func(string)
}
