package gobserve

import (
	"context"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/silence_check"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/silence_check/option"
	"github.com/spf13/cobra"
)

func silenceCommand(
	c *Clients,
	t *terminal.Terminal,
) *cobra.Command {
	o := option.New()
	result := &cobra.Command{
		Use:   constant.SilenceUsage,
		Short: "Alertmanager silences through gobserved, and setting one for an alert rule",
		Args:  cobra.NoArgs,
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			v := c.Observe()
			defer v.Close()
			silence_check.Check(context.Background(), o, v, t)
		},
	}
	f := result.Flags()
	f.StringVar(&o.Instance, constant.InstanceFlag, "", constant.InstanceUsage)
	f.BoolVar(
		&o.Copyable,
		argumentConstant.Copyable,
		false,
		constant.CopyableUsage,
	)
	f.BoolVar(&o.Notation, argumentConstant.Notation, false, "JSON output")
	f.BoolVar(&o.All, argumentConstant.All, false, "Include filtered in output")
	f.StringVar(
		&o.Set,
		argumentConstant.Set,
		"",
		"Alert rule name, creates or updates its silence",
	)
	f.DurationVar(
		&o.Duration,
		argumentConstant.Duration,
		0,
		"Silence duration for --set, default 10m",
	)

	return result
}
