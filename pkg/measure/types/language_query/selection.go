package language_query

import "github.com/funtimecoding/soil/pkg/measure/constant"

type Selection struct {
	Criterion constant.LanguageCriterion
	Name      string
	Path      string
	Shebang   string
}
