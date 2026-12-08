package view

import "github.com/funtimecoding/soil/pkg/source/index/cache"

func New(
	snapshots *cache.Cache,
	full bool,
) *View {
	return &View{snapshots: snapshots, full: full}
}
