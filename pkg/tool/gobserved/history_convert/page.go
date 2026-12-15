package history_convert

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context/paginate"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
)

func Page(
	records []record.Record,
	limit int,
	offset int,
) *RecordPage {
	all := Records(records)

	return &RecordPage{
		Total:   len(all),
		Records: paginate.Slice(all, limit, offset),
	}
}
