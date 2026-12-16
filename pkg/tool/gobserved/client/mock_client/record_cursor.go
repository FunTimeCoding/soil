package mock_client

import "github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"

func recordCursor(r client.HistoryRecord) uint {
	return uint(r.Identifier)
}
