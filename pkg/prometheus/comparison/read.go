package comparison

import "github.com/prometheus/prometheus/promql/parser"

func Read(query string) []*Comparison {
	e, f := parser.NewParser(parser.Options{}).ParseExpr(query)

	if f != nil {
		return nil
	}

	return collect(e)
}
