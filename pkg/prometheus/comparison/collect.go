package comparison

import "github.com/prometheus/prometheus/promql/parser"

func collect(e parser.Expr) []*Comparison {
	b, okay := unwrap(e).(*parser.BinaryExpr)

	if !okay {
		return nil
	}

	if b.Op.IsComparisonOperator() {
		return []*Comparison{New(b)}
	}

	if b.Op.IsSetOperator() {
		return append(collect(b.LHS), collect(b.RHS)...)
	}

	return nil
}
