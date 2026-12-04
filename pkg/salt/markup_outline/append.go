package markup_outline

import (
	"github.com/funtimecoding/soil/pkg/salt/types/line"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"slices"
	"strings"
)

func (b *Builder) append(
	content string,
	number int,
) {
	if b.current == nil {
		b.current = line.New()
	}

	if !b.current.Placed && strings.TrimSpace(content) != "" {
		b.current.Placed = true
		b.current.Guards = slices.Clone(b.guards)
		b.current.Number = number
	}

	b.current.Text = join.Empty(b.current.Text, content)
}
