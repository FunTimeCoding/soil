package diff_report

import "github.com/funtimecoding/soil/pkg/tool/gosourced/types/symbol"

func memberSymbols(symbols map[string]*symbol.Symbol) map[string][]*symbol.Symbol {
	result := map[string][]*symbol.Symbol{}

	for _, s := range symbols {
		result[s.Member()] = append(result[s.Member()], s)
	}

	return result
}
