package gobserve

import (
	"context"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/log_check"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/log_check/option"
	"github.com/spf13/cobra"
	"time"
)

func logCommand(
	c *Clients,
	o *option.Log,
	t *terminal.Terminal,
) *cobra.Command {
	result := &cobra.Command{
		Use:   constant.LogUsage,
		Short: "Loki logs through gobserved, a container overview or one container's entries",
		Args:  cobra.MaximumNArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			if len(arguments) > 0 {
				o.Container = arguments[0]
			}

			v := c.Observe()
			defer v.Close()
			log_check.Check(context.Background(), o, v, t)
		},
	}
	f := result.Flags()
	f.StringVar(
		&o.Instance,
		constant.InstanceFlag,
		"",
		constant.LokiInstanceUsage,
	)
	f.StringVar(
		&o.Namespace,
		argumentConstant.Namespace,
		"",
		"Only the container's lines from this namespace",
	)
	f.BoolVar(
		&o.Copyable,
		argumentConstant.Copyable,
		false,
		constant.CopyableUsage,
	)
	f.DurationVar(
		&o.MaximumAge,
		argumentConstant.Since,
		time.Hour,
		"Time range to query",
	)
	f.StringVar(&o.Route, argumentConstant.Route, "", "Filter by HTTP route")
	f.StringVar(
		&o.Message,
		argumentConstant.Message,
		"",
		"Filter by message field",
	)
	f.BoolVarP(
		&o.BodyOnly,
		argumentConstant.Body,
		"b",
		false,
		"Output only the body field",
	)
	f.IntVarP(
		&o.Limit,
		argumentConstant.Limit,
		"n",
		10,
		"Maximum number of log entries",
	)

	return result
}
