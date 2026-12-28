package metric

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client/document_projection"
)

func (m *Metric) CountReconcile(
	collection string,
	o *document_projection.Outcome,
) {
	m.reconciled.WithLabelValues(
		collection,
		constant.OutcomePushed,
	).Add(float64(o.Pushed))
	m.reconciled.WithLabelValues(
		collection,
		constant.OutcomeSwept,
	).Add(float64(o.Swept))
	m.reconciled.WithLabelValues(
		collection,
		constant.OutcomeFailed,
	).Add(float64(len(o.Failures)))
}
