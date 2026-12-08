package goband

import "github.com/spf13/cobra"

func status(x *Context) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show provisioning, redirection, consent and power state",
		Args:  cobra.NoArgs,
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			x.Terminal.EmitValue(readStatus(x), nil)
		},
	}
}
