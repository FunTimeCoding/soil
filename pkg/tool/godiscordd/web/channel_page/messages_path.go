package channel_page

import (
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
)

func MessagesPath(
	guild snowflake.ID,
	channel snowflake.ID,
) string {
	return join.Empty(ChannelPath(guild, channel), constant.MessagesPart)
}
