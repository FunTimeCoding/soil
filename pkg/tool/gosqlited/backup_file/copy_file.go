package backup_file

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"io"
	"os"
)

func copyFile(
	source string,
	target string,
	mode os.FileMode,
) error {
	s, e := os.Open(source)

	if e != nil {
		return fmt.Errorf("open backup: %w", e)
	}

	defer errors.LogClose(s)
	t, f := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)

	if f != nil {
		return fmt.Errorf("create staged store: %w", f)
	}

	if _, g := io.Copy(t, s); g != nil {
		errors.LogClose(t)

		return fmt.Errorf("copy backup: %w", g)
	}

	if h := t.Sync(); h != nil {
		errors.LogClose(t)

		return fmt.Errorf("sync staged store: %w", h)
	}

	return t.Close()
}
