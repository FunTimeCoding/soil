package example

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/discord"
	"github.com/funtimecoding/soil/pkg/console"
)

func DeleteLoop(x context.Context) {
	a := argument.NewSimple("discord-delete-loop")
	a.String(
		constant.DeleteLoopArgument,
		"",
		"Delete messages in a loop, requires channel",
	)
	a.ParseSimple()
	h := a.GetString(constant.DeleteLoopArgument)

	if h == "" {
		return
	}

	c := discord.NewEnvironment()
	defer c.Close()
	channel := snowflake.MustParse(h)

	for {
		deleted := c.MustClear(x, channel)

		if deleted == 0 {
			break
		}

		console.Format("Deleted: %d\n", deleted)
	}
}
