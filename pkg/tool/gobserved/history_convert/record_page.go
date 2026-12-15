package history_convert

import "github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"

type RecordPage struct {
	Total   int                    `json:"total"`
	Records []server.HistoryRecord `json:"records"`
}
