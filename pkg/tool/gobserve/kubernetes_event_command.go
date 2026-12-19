package gobserve

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/check/event"
	"github.com/funtimecoding/soil/pkg/kubernetes/check/event/option"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/spf13/cobra"
)

func kubernetesEventCommand(c *Clients) *cobra.Command {
	o := option.New()
	result := &cobra.Command{
		Use:   constant.EventUsage,
		Short: "Kubernetes events, after deleting old and irrelevant ones when cleaning",
		Args:  cobra.NoArgs,
		Run: func(
			m *cobra.Command,
			_ []string,
		) {
			event.Check(m.Context(), o, c.Kubernetes())
		},
	}
	f := result.Flags()
	f.BoolVar(&o.Notation, argumentConstant.Notation, false, "JSON output")
	f.BoolVar(&o.All, argumentConstant.All, false, "Include filtered in output")
	f.BoolVar(
		&o.Clean,
		argumentConstant.Clean,
		false,
		"Delete events older than 7 days",
	)

	return result
}
