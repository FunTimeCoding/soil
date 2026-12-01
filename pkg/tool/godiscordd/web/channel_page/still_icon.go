package channel_page

import (
	"fmt"
	"github.com/disgoorg/disgo/discord"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
)

func stillIcon(g *discord.OAuth2Guild) string {
	if g.Icon == nil {
		return ""
	}

	return fmt.Sprintf(constant.StillIconLocator, g.ID, *g.Icon)
}
