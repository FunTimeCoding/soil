package service

import (
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/gw2/combat_log"
	gw2Constant "github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goarcdpsd/constant"
	"os"
)

func (s *Service) unzippedLogs(entries []os.DirEntry) []error {
	names := make(map[string]bool, len(entries))

	for _, n := range entries {
		names[n.Name()] = true
	}

	cutoff := s.clock().Add(-constant.ZipGrace)
	var result []error

	for _, n := range entries {
		name := n.Name()

		if n.IsDir() || !combat_log.Raw(name) || s.unzipped[name] ||
			names[join.Empty(name, gw2Constant.ZippedLogSuffix)] {
			continue
		}

		i, e := n.Info()

		if e != nil || i.ModTime().After(cutoff) {
			continue
		}

		s.unzipped[name] = true
		result = append(
			result,
			unexpected.Format("arcdps never zipped log %s", name),
		)
	}

	return result
}
