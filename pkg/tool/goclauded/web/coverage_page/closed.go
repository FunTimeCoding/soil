package coverage_page

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/domain/tool_coverage"
	"maragu.dev/gomponents"
)

func Closed(e *tool_coverage.Server) gomponents.Node {
	return opening(e).Response()
}
