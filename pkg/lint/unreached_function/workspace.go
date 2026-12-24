package unreached_function

import (
	"github.com/funtimecoding/soil/pkg/go_mod"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	sourceConstant "github.com/funtimecoding/soil/pkg/source/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"golang.org/x/mod/modfile"
	"os"
	"path/filepath"
)

func workspace(directories []string) (string, func(), error) {
	d, e := os.MkdirTemp("", constant.UnreachedWorkspace)

	if e != nil {
		return "", nil, e
	}

	done := func() { system.Remove(d) }
	w := new(modfile.WorkFile)
	w.Syntax = new(modfile.FileSyntax)

	if f := w.AddGoStmt(go_mod.ReadDirectory(directories[0]).Go.Version); f != nil {
		done()

		return "", nil, f
	}

	for _, v := range directories {
		if f := w.AddUse(v, ""); f != nil {
			done()

			return "", nil, f
		}
	}

	result := filepath.Join(d, sourceConstant.WorkspaceFile)

	if f := os.WriteFile(result, modfile.Format(w.Syntax), 0o600); f != nil {
		done()

		return "", nil, f
	}

	return result, done, nil
}
