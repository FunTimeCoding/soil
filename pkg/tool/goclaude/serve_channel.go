package goclaude

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/model_context/channel"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/command_context"
	"github.com/funtimecoding/soil/pkg/tool/goclaude/constant"
	"github.com/spf13/cobra"
	"time"
)

func serveChannel(
	c *command_context.Context,
	r face.Reporter,
) *cobra.Command {
	var interval int
	result := &cobra.Command{
		Use:   "channel",
		Short: "Serve goclauded queue entries as channel events over stdio",
		Args:  cobra.NoArgs,
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			s := channel.New(constant.Identity, constant.ChannelInstructions, r)
			defer s.Close()
			go runChannel(
				o.Context(),
				c,
				s,
				time.Duration(interval)*time.Second,
				recovery.New(logger.New(o.Context()), r),
			)
			s.Serve()
		},
	}
	result.Flags().IntVar(
		&interval,
		"interval",
		constant.ChannelInterval,
		"poll interval in seconds",
	)

	return result
}
