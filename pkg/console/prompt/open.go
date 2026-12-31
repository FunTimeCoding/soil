package prompt

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/console/constant"
	"os"
)

func Open() (*Prompt, error) {
	f, e := os.OpenFile(constant.TerminalPath, os.O_RDWR, 0)

	if e != nil {
		return nil, fmt.Errorf("a terminal is needed to ask: %w", e)
	}

	return New(f, f, f), nil
}
