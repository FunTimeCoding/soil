package repository

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func (r *Repository) siblingFile(
	sibling string,
	relative string,
) (string, bool) {
	if cached, found := r.siblingContent[relative]; found {
		return cached, true
	}

	b, present := r.trees.Tree(r.Absolute(sibling)).Content(
		strings.TrimPrefix(
			relative,
			join.Empty(sibling, stringsConstant.Slash),
		),
	)

	if !present {
		return "", false
	}

	result := string(b)
	r.siblingContent[relative] = result

	return result, true
}
