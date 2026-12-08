package repository

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/lint/pointer"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/vfs"
	"strings"
)

func (r *Repository) Literal(
	directory string,
	needle string,
) bool {
	contents, found := r.contents[directory]

	if !found {
		if strings.HasPrefix(directory, soil.ParentDirectory) {
			contents = r.siblingLiterals(directory)
		} else {
			prefix := join.Empty(directory, stringsConstant.Slash)

			for _, p := range r.Scope {
				if strings.HasSuffix(p, soil.MarkdownExtension) {
					continue
				}

				if directory == "" || strings.HasPrefix(p, prefix) {
					contents = append(contents, vfs.ReadString(r.Files, p))
				}
			}
		}

		r.contents[directory] = contents
	}

	for _, content := range contents {
		if pointer.ContainsLiteral(content, needle) {
			return true
		}
	}

	return false
}
