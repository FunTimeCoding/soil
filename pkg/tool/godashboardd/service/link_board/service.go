package link_board

import "github.com/funtimecoding/soil/pkg/tool/godashboardd/store"

type Service struct {
	store  *store.Store
	labels map[string]bool
}
