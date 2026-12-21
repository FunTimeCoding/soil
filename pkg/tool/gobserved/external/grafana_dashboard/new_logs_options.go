package grafana_dashboard

import (
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/grafana/request"
)

func newLogsOptions() *request.LogsOptions {
	result := request.NewLogsOptions()
	result.ShowTime = true
	result.Wrap = true
	result.Details = true
	result.SortOrder = grafanaConstant.DescendingOrder
	result.Deduplication = grafanaConstant.NoDeduplication

	return result
}
