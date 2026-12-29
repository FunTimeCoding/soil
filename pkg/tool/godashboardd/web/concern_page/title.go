package concern_page

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/concern_card"
	"strings"
)

func Title(c *concern_card.Card) string {
	if c.Kind == "" {
		return c.Service
	}

	words := strings.ReplaceAll(c.Kind, "_", " ")

	return join.Empty(strings.ToUpper(words[:1]), words[1:])
}
