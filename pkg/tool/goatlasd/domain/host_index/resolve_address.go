package host_index

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"

func (s *Index) ResolveAddress(address string) (*host.Host, bool) {
	result, okay := s.address[address]

	return result, okay
}
