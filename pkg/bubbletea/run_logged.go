package bubbletea

import (
	"charm.land/bubbletea/v2"
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func RunLogged(
	x context.Context,
	m tea.Model,
	path string,
) {
	system.EnsurePathExists(filepath.Dir(path))
	f := Log(path)
	defer errors.LogClose(f)
	Run(x, m)
}
