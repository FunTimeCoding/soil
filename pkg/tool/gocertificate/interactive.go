package gocertificate

import (
	"github.com/mattn/go-isatty"
	"os"
)

func interactive(v any) bool {
	f, okay := v.(*os.File)

	return okay && isatty.IsTerminal(f.Fd())
}
