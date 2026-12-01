package channel_page

import (
	"github.com/disgoorg/snowflake/v2"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
)

func ChannelPath(
	guild snowflake.ID,
	channel snowflake.ID,
) string {
	return join.Empty(
		GuildPath(guild),
		constant.ChannelsPart,
		stringsConstant.Slash,
		channel.String(),
	)
}
