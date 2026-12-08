package named_entry

import "github.com/funtimecoding/soil/pkg/vfs/types/tree_entry"

type Entry struct {
	name  string
	entry *tree_entry.Entry
}
