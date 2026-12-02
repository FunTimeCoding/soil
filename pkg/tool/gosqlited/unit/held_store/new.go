package held_store

import "github.com/funtimecoding/soil/pkg/tool/gosqlited/types/holder"

func New() *Store {
	return &Store{Holders: []*holder.Holder{}}
}
