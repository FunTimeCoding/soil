package channel_page

import (
	"github.com/disgoorg/snowflake/v2"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
)

func GuildPath(guild snowflake.ID) string {
	return join.Empty(
		constant.GuildsPath,
		stringsConstant.Slash,
		guild.String(),
	)
}
