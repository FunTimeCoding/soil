package comparison

import "github.com/prometheus/prometheus/promql/parser"

func unwrap(e parser.Expr) parser.Expr {
	for {
		p, okay := e.(*parser.ParenExpr)

		if !okay {
			return e
		}

		e = p.Expr
	}
}
