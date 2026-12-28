package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/generated/client"
	"io"
)

type Client interface {
	GetLogs(
		x context.Context,
		p *client.GetLogsParams,
	) (client.LogsResponse, error)
	GetReports(x context.Context) ([]client.ReportResponse, error)
	GetLogFiles(x context.Context) ([]client.LogFile, error)
	PutLogFile(
		x context.Context,
		name string,
		body io.Reader,
	) error
	Reachable(x context.Context) error
	Close()
}
