package gobserve

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/check/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/check/alert/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/spf13/cobra"
)

func alertCommand(c *Clients) *cobra.Command {
	o := option.New()
	result := &cobra.Command{
		Use:   constant.AlertUsage,
		Short: "Prometheus alerts from Alertmanager, with their rules",
		Args:  cobra.NoArgs,
		Run: func(
			_ *cobra.Command,
			_ []string,
		) {
			a := c.Alertmanager()
			defer a.Close()
			p := c.Prometheus()
			defer p.Close()
			alert.Check(o, a, p)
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
