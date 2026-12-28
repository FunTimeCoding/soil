package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"
)

type Client interface {
	GetCallers(
		x context.Context,
		p *client.GetCallersParams,
	) (client.Callers, error)
	GetDiff(
		x context.Context,
		p *client.GetDiffParams,
	) (client.DiffResponse, error)
	GetUsage(
		x context.Context,
		p *client.GetUsageParams,
	) (client.Usage, error)
	PostCheck(
		x context.Context,
		b client.CheckRequest,
	) (client.CheckResponse, error)
	PostIndexPrune(x context.Context) ([]string, error)
	PostParameterAddition(
		x context.Context,
		b client.AdditionRequest,
	) (client.AdditionResponse, error)
	Reachable(x context.Context) error
	Close()
}
