package view

import "github.com/funtimecoding/soil/pkg/source/index/cache"

type View struct {
	snapshots *cache.Cache
	full      bool
}
