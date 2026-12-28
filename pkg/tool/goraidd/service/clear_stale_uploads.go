package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"os"
	"path/filepath"
)

func (s *Service) ClearStaleUploads(x context.Context) []error {
	uploads, e := filepath.Glob(
		filepath.Join(s.logPath, constant.UploadPattern),
	)

	if e != nil {
		return []error{e}
	}

	cutoff := s.clock().Add(-constant.StaleUploadAge)
	var result []error

	for _, p := range uploads {
		if x.Err() != nil {
			break
		}

		i, f := os.Stat(p)

		if f != nil || i.ModTime().After(cutoff) {
			continue
		}

		if g := os.Remove(p); g != nil {
			result = append(result, g)
		}
	}

	return result
}
