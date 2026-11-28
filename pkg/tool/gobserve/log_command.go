package gobserve

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/check/loki"
	"github.com/funtimecoding/soil/pkg/prometheus/check/loki/option"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/spf13/cobra"
	"time"
)

func logCommand() *cobra.Command {
	o := option.New()
	result := &cobra.Command{
		Use:   constant.LogUsage,
		Short: "Loki logs, a namespace overview or one namespace's entries",
		Args:  cobra.MaximumNArgs(1),
		Run: func(
			_ *cobra.Command,
			arguments []string,
		) {
			if len(arguments) > 0 {
				o.Namespace = arguments[0]
			}

			o.Namespaces = environment.Slice(
				prometheusConstant.LokiNamespaceEnvironment,
			)
			o.Exclude = environment.Slice(
				prometheusConstant.LokiExcludeEnvironment,
			)
			loki.Check(o)
		},
	}
	f := result.Flags()
	f.BoolVar(
		&o.Copyable,
		argumentConstant.Copyable,
		false,
		constant.CopyableUsage,
	)
	f.DurationVar(
		&o.Since,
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
