package entry

import "github.com/funtimecoding/soil/pkg/tool/gosourced/types/symbol"

type Entry struct {
	Class  string
	Source *symbol.Symbol
	Target *symbol.Symbol
}
