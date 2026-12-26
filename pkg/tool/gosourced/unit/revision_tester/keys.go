package revision_tester

import "github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_revision"

func Keys(r *symbol_revision.Revision) []string {
	var result []string

	for _, s := range r.Symbols {
		result = append(result, s.Key())
	}

	return result
}
