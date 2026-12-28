package service

import (
	"bufio"
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"os"
	"path/filepath"
)

func (s *Service) sendLog(
	x context.Context,
	name string,
) error {
	f, e := os.Open(filepath.Join(s.logPath, name))

	if e != nil {
		return e
	}

	defer errors.LogClose(f)

	return s.guard.Attempt(
		x,
		func(y context.Context) error {
			return s.raid.PutLogFile(y, name, bufio.NewReader(f))
		},
	)
}
