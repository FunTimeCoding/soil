package outpost_collector

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/domain/host_index"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"github.com/funtimecoding/soil/pkg/tool/gooutpostd/generated/client"
	"strings"
)

func resolveHost(
	s *host_index.Index,
	host *client.Host,
) (*host.Host, bool) {
	for _, name := range []string{
		host.Hostname,
		strings.SplitN(host.Hostname, stringsConstant.Dot, 2)[0],
	} {
		if v, okay := s.Resolve(name); okay {
			return v, true
		}
	}

	if host.HardwareAddresses == nil {
		return nil, false
	}

	for _, address := range *host.HardwareAddresses {
		if v, okay := s.ResolveHardware(address); okay {
			return v, true
		}
	}

	return nil, false
}
