package markup_outline

import (
	"github.com/funtimecoding/soil/pkg/salt/types/guard"
	"github.com/funtimecoding/soil/pkg/salt/types/line"
	"github.com/funtimecoding/soil/pkg/salt/types/outline_tag"
)

type Builder struct {
	guards  []*guard.Guard
	lines   []*line.Line
	current *line.Line
	tags    []*outline_tag.Tag
}
