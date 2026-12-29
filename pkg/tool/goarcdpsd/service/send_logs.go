package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/gw2/combat_log"
	"os"
	"path/filepath"
)

func (s *Service) SendLogs(x context.Context) []error {
	entries, e := os.ReadDir(s.logPath)

	if e != nil {
		return []error{e}
	}

	result := s.unzippedLogs(entries)
	received, f := s.receivedSizes(x)

	if f != nil {
		return append(result, f)
	}

	for _, n := range entries {
		if x.Err() != nil {
			return result
		}

		if n.IsDir() || !combat_log.Zipped(n.Name()) {
			continue
		}

		i, g := os.Stat(filepath.Join(s.logPath, n.Name()))

		if g != nil {
			result = append(result, g)

			continue
		}

		if i.Size() == 0 {
			continue
		}

		if size, okay := received[n.Name()]; okay && size == i.Size() {
			continue
		}

		if size, okay := s.refused[n.Name()]; okay && size == i.Size() {
			continue
		}

		h := s.sendLog(x, n.Name())

		if h == nil {
			s.logger.Structured("log_sent", "name", n.Name(), "size", i.Size())

			continue
		}

		if validation.Is(h) {
			s.refused[n.Name()] = i.Size()
			result = append(
				result,
				unexpected.Format("goraidd refused log %s: %v", n.Name(), h),
			)

			continue
		}

		result = append(result, h)

		if unavailable.Is(h) {
			return result
		}
	}

	return result
}
