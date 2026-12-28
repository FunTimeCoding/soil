package environment

import (
	"bufio"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"os"
	"strings"
)

func Load(path string) error {
	f, e := os.Open(path)

	if os.IsNotExist(e) {
		return nil
	}

	if e != nil {
		return e
	}

	defer errors.LogClose(f)
	s := bufio.NewScanner(f)

	for number := 1; s.Scan(); number++ {
		line := strings.TrimSpace(s.Text())

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		name, value, okay := strings.Cut(line, "=")

		if !okay || name == "" {
			return unexpected.Format(
				"%s line %d is no NAME=value",
				path,
				number,
			)
		}

		if g := os.Setenv(name, value); g != nil {
			return g
		}
	}

	return s.Err()
}
