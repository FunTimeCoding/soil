package host_index

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/host"

type Index struct {
	name     map[string]*host.Host
	address  map[string]*host.Host
	hardware map[string]*host.Host
}
