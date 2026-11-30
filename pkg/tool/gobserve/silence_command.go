package gobserve

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/check/silence"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/check/silence/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/spf13/cobra"
)

func silenceCommand(c *Clients) *cobra.Command {
	o := option.New()
	result := &cobra.Command{
		Use:   constant.SilenceUsage,
		Short: "Alertmanager silences, and setting one for an alert rule",
		Args:  cobra.NoArgs,
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			a := c.Alertmanager()
			defer a.Close()
			p := c.Prometheus()
			defer p.Close()
			silence.Check(o, a, p)
		},
	}
	f := result.Flags()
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
