package gobserve

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/check/alert"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/check/alert/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/spf13/cobra"
)

func opsgenieAlertCommand(c *Clients) *cobra.Command {
	o := option.New()
	result := &cobra.Command{
		Use:   constant.AlertUsage,
		Short: "Opsgenie alerts",
		Args:  cobra.NoArgs,
		Run: func(
			m *cobra.Command,
			_ []string,
		) {
			g := c.Opsgenie()
			defer g.Close()
			alert.Check(m.Context(), o, g)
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

	return result
}
