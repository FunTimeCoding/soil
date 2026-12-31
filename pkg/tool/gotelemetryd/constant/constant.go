package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"gotelemetryd",
	"Usage telemetry collector",
	"gotelemetryd",
).WithInstructions(
	"Usage telemetry across all surfaces (MCP, CLI, REST, web). Query tool usage heatmaps, filter by tool, surface, actor, and time window. Also the open error issues services report here: list, inspect, and delete them once resolved.",
)

const (
	Query   = "query"
	Summary = "summary"

	Tool      = "tool"
	Surface   = "surface"
	Actor     = "actor"
	Kind      = "kind"
	Outcome   = "outcome"
	Start     = "start"
	End       = "end"
	Limit     = "limit"
	Dimension = "dimension"

	SurfaceModelContext = "model_context"
	SurfaceCommandLine  = "command_line"
	SurfaceWeb          = "web"
	SurfaceWebService   = "web_service"

	OutcomeSuccess = "success"
	OutcomeError   = "error"

	HeatmapTitle = "Heatmap"
	HeatmapPath  = "/"
	EventsTitle  = "Events"
	EventsPath   = "/events"

	WindowParameter    = "window"
	DimensionParameter = "dimension"
	PageParameter      = "page"
	DefaultWindow      = "24h"
	EventPageSize      = 50

	IngestPattern   = "POST /api/events"
	IngestOperation = "PostEvent"
)
