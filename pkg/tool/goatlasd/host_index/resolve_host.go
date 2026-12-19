package host_index

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"

func (s *Index) ResolveHost(
	address string,
	hardwareAddress string,
) (*host.Host, bool) {
	if result, okay := s.ResolveAddress(address); okay {
		return result, true
	}

	return s.ResolveHardware(hardwareAddress)
}
