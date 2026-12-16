package gofix

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"go/format"
	"go/token"
	"sort"
)

func (r *run) spliceEdits(
	fileSet *token.FileSet,
	edits []Edit,
	directory string,
) {
	grouped := fileEdits(fileSet, edits, directory)

	for path, fileEdits := range grouped {
		sort.Slice(
			fileEdits,
			func(i, j int) bool {
				return fileEdits[i].offset > fileEdits[j].offset
			},
		)
		original, e := r.workspace.Read(path)

		if e != nil {
			errors.Printf("read %s: %s\n", path, e)

			continue
		}

		modified := make([]byte, len(original))
		copy(modified, original)

		for _, fe := range fileEdits {
			modified = splice(
				modified,
				fe.offset,
				fe.length,
				[]byte(fe.newText),
			)
		}

		if formatted, f := format.Source(modified); f == nil {
			modified = formatted
		}

		if e = r.workspace.Write(path, modified); e != nil {
			errors.Printf("write %s: %s\n", path, e)
		}
	}
}
