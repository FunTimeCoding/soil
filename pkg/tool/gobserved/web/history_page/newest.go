package history_page

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"slices"
)

func newest(records []record.Record) []record.Record {
	result := slices.Clone(records)
	slices.SortStableFunc(
		result,
		func(a record.Record, b record.Record) int {
			return b.Start.Compare(a.Start)
		},
	)

	return result[:min(len(result), constant.HistoryRecordCap)]
}
