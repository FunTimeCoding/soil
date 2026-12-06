package gofix

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/lint/segment"
	"github.com/funtimecoding/soil/pkg/source/types/tree_entry"
	"github.com/funtimecoding/soil/pkg/source/warm_tree"
	"github.com/funtimecoding/soil/pkg/tool/gofix/workspace"
	"go/ast"
	"path/filepath"
	"strings"
)

func referencesThrough(
	violations []Violation,
	loadedFiles map[string]bool,
	directory string,
	r *output.Results,
	w *workspace.Workspace,
) {
	var renames []ExportedRename

	for _, v := range violations {
		if v.fix == "" {
			continue
		}

		if !ast.IsExported(v.ident.Name) {
			continue
		}

		renames = append(
			renames,
			ExportedRename{
				oldName: v.ident.Name,
				newName: segment.ReplaceSegment(v.ident.Name, v.segment, v.fix),
			},
		)
	}

	if len(renames) == 0 {
		return
	}

	t := warm_tree.New(directory)
	ignored := t.IgnoreMatcher()
	t.Visit(
		func(
			relative string,
			_ *tree_entry.Entry,
		) bool {
			return !ignored(relative)
		},
		func(
			relative string,
			_ *tree_entry.Entry,
		) {
			path := filepath.Join(directory, filepath.FromSlash(relative))

			if !strings.HasSuffix(relative, soil.GoExtension) ||
				ignored(relative) ||
				loadedFiles[path] {
				return
			}

			fixFileReferences(path, renames, r, w)
		},
	)
}
