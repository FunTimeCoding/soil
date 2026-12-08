package view

import "github.com/funtimecoding/soil/pkg/source/index"

func (v *View) Snapshot(root string) *index.Snapshot {
	return v.snapshots.Snapshot(root)
}
