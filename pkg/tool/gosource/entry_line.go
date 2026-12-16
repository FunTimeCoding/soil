package gosource

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosource/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"
)

func entryLine(e client.Entry) string {
	switch {
	case e.Source != nil && e.Target != nil:
		return join.Space(
			e.Class,
			locationText(e.Target),
			constant.SourceArrow,
			locationText(e.Source),
		)
	case e.Target != nil:
		return join.Space(e.Class, locationText(e.Target))
	default:
		return join.Space(e.Class, locationText(e.Source))
	}
}
