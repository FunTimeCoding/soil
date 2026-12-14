package comparison

import "github.com/prometheus/prometheus/promql/parser"

func New(b *parser.BinaryExpr) *Comparison {
	result := &Comparison{
		Left:     unwrap(b.LHS).String(),
		Operator: b.Op.String(),
		Right:    unwrap(b.RHS).String(),
	}

	if n, okay := unwrap(b.RHS).(*parser.NumberLiteral); okay {
		result.Constant = true
		result.Number = n.Val
	}

	return result
}
