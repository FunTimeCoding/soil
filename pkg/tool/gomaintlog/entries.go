package gomaintlog

import (
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlog/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/face"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/entry_filter"
	"github.com/spf13/cobra"
)

func entries(
	c face.Client,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   "entries",
		Short: "List maintenance log entries, newest first",
		Args:  cobra.NoArgs,
		Run: func(
			o *cobra.Command,
			_ []string,
		) {
			f := entry_filter.New()
			flags := o.Flags()

			if flags.Changed(constant.SystemFlag) {
				f.System(stringFlag(o, constant.SystemFlag))
			}

			if flags.Changed(constant.ServiceFlag) {
				f.Service(stringFlag(o, constant.ServiceFlag))
			}

			if flags.Changed(constant.ActorFlag) {
				f.Actor(stringFlag(o, constant.ActorFlag))
			}

			if flags.Changed(constant.LimitFlag) {
				limit, e := flags.GetInt(constant.LimitFlag)
				cobra.CheckErr(e)
				f.Limit(limit)
			}

			t.EmitValue(c.GetEntries(o.Context(), f))
		},
	}
	result.Flags().String(
		constant.SystemFlag,
		"",
		"only entries for this system",
	)
	result.Flags().String(
		constant.ServiceFlag,
		"",
		"only entries for this service",
	)
	result.Flags().String(constant.ActorFlag, "", "only entries by this actor")
	result.Flags().Int(constant.LimitFlag, 0, "at most this many entries")

	return result
}
