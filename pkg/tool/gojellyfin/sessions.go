package gojellyfin

import "github.com/spf13/cobra"

func sessions(x *Context) *cobra.Command {
	return &cobra.Command{
		Use:   "sessions",
		Short: "List active playback sessions",
		Args:  cobra.NoArgs,
		Run: func(
			c *cobra.Command,
			_ []string,
		) {
			x.Terminal.EmitValue(x.Client.ListSessions(c.Context()))
		},
	}
}
