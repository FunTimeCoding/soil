package service

import (
	"archive/zip"
	"errors"
	soilErrors "github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/gw2/combat_log"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"io"
	"os"
	"path/filepath"
)

func (s *Service) StoreLogFile(
	name string,
	body io.Reader,
) error {
	if !combat_log.Zipped(name) {
		return validation.New("not a zipped log's name: %s", name)
	}

	staging, e := os.CreateTemp(s.logPath, constant.UploadPattern)

	if e != nil {
		return e
	}

	defer discard(staging.Name())
	size, f := io.Copy(staging, body)

	if g := staging.Close(); f == nil {
		f = g
	}

	if errors.Is(f, io.ErrUnexpectedEOF) {
		return validation.New("log was cut off: %s", name)
	}

	if f != nil {
		return f
	}

	archive, h := zip.OpenReader(staging.Name())

	if h != nil {
		return validation.New("not a complete zip: %s", name)
	}

	soilErrors.LogClose(archive)

	if i := os.Chmod(staging.Name(), 0o644); i != nil {
		return i
	}

	if j := os.Rename(
		staging.Name(),
		filepath.Join(s.logPath, name),
	); j != nil {
		return j
	}

	s.logger.Structured("log_file_stored", "name", name, "size", size)

	return nil
}
