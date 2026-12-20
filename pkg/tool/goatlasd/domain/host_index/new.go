package host_index

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"

func New() *Index {
	return &Index{
		name:     map[string]*host.Host{},
		address:  map[string]*host.Host{},
		hardware: map[string]*host.Host{},
	}
}
