package rule_query

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
)

func (q *Query) Validate() error {
	switch q.Type {
	case "", prometheusConstant.AlertType, prometheusConstant.RecordType, prometheusConstant.AllType:
		return nil
	}

	return validation.New(
		"invalid type: %s (expected alert, record, or all)",
		q.Type,
	)
}
