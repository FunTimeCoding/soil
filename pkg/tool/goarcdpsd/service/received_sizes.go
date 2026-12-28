package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/generated/client"
)

func (s *Service) receivedSizes(x context.Context) (map[string]int64, error) {
	var files []client.LogFile
	e := s.guard.Attempt(
		x,
		func(y context.Context) error {
			var f error
			files, f = s.raid.GetLogFiles(y)

			return f
		},
	)

	if e != nil {
		return nil, e
	}

	result := make(map[string]int64, len(files))

	for _, f := range files {
		result[f.Name] = f.Size
	}

	return result, nil
}
