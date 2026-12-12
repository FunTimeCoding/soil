package gobserve

import (
	"context"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/alert_check"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/alert_check/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/spf13/cobra"
)

func alertCommand(
	c *Clients,
	t *terminal.Terminal,
) *cobra.Command {
	o := option.New()
	result := &cobra.Command{
		Use:   constant.AlertUsage,
		Short: "Prometheus alerts through gobserved, with their rules",
		Args:  cobra.NoArgs,
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			v := c.Observe()
			defer v.Close()
			alert_check.Check(context.Background(), o, v, t)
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
	f.BoolVar(
		&o.Critical,
		argumentConstant.Critical,
		false,
		"Critical severity only",
	)
	f.BoolVar(
		&o.Warning,
		argumentConstant.Warning,
		false,
		"Warning severity only",
	)
	f.BoolVar(&o.Extended, argumentConstant.Extended, false, "Extended output")
	f.BoolVar(
		&o.Suppressed,
		argumentConstant.Suppressed,
		false,
		"Include suppressed",
	)
	f.BoolVar(&o.Rules, argumentConstant.Rules, false, "Print rules")
	f.BoolVar(&o.Firing, argumentConstant.Firing, false, "Print firing rules")
	f.BoolVar(
		&o.Fingerprint,
		argumentConstant.Fingerprint,
		false,
		"Fingerprint column",
	)

	return result
}
