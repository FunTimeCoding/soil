package held_store

import "github.com/funtimecoding/soil/pkg/tool/gosqlited/types/holder"

type Store struct {
	Holders []*holder.Holder
	Asked   [][]string
}
