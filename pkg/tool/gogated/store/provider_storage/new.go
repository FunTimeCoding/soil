package provider_storage

import "github.com/funtimecoding/soil/pkg/tool/gogated/store"

func New(s *store.Store) *Storage {
	return &Storage{Store: s}
}
