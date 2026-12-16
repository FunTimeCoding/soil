package gojellyfin

import (
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/generated/client"
	"github.com/spf13/cobra"
	"strconv"
)

func volume(x *Context) *cobra.Command {
	return &cobra.Command{
		Use:   "volume <session-identifier> <level>",
		Short: "Set a session's volume (0-100)",
		Args:  cobra.ExactArgs(2),
		Run: func(
			command *cobra.Command,
			arguments []string,
		) {
			level, e := strconv.Atoi(arguments[1])

			if e != nil {
				x.Terminal.Exitf("invalid level: %s\n", arguments[1])
			}

			x.Terminal.EmitDone(
				x.Client.SetVolume(
					command.Context(),
					arguments[0],
					client.SetVolumeJSONRequestBody{Level: level},
				),
			)
		},
	}
}
