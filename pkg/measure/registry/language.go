package registry

import (
	"github.com/funtimecoding/soil/pkg/measure/constant"
	"github.com/funtimecoding/soil/pkg/measure/language"
	"github.com/funtimecoding/soil/pkg/measure/types/language_query"
)

func (r *Registry) Language(q *language_query.Query) *language.Language {
	c := q.Criteria()

	switch c.Criterion {
	case constant.LanguageNameCriterion:
		return r.matchName(c.Name)
	case constant.LanguagePathCriterion:
		return r.matchPath(c.Path)
	case constant.LanguageShebangCriterion:
		return r.matchShebang(c.Shebang)
	default:
		return nil
	}
}
