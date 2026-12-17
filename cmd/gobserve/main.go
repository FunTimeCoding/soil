package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie"
	"github.com/funtimecoding/soil/pkg/errors/sentry"
	sentryFace "github.com/funtimecoding/soil/pkg/errors/sentry/face"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	kubernetesFace "github.com/funtimecoding/soil/pkg/kubernetes/face"
	"github.com/funtimecoding/soil/pkg/prometheus/amtool"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/common"
	"github.com/funtimecoding/soil/pkg/tool/gobserve"
	gobserveConstant "github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/log_check/option"
	observeClient "github.com/funtimecoding/soil/pkg/tool/gobserved/client"
	observeFace "github.com/funtimecoding/soil/pkg/tool/gobserved/face"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gobserveConstant.Identity)
			defer func() { s.Flush(recover()) }()
			c := gobserve.NewClients()
			c.Sentry = func() sentryFace.SentryClient { return sentry.NewEnvironment() }
			c.Kubernetes = func() kubernetesFace.KubernetesClient {
				return client.NewEnvironment()
			}
			c.Opsgenie = func() *opsgenie.Client { return common.Opsgenie() }
			c.Observe = func() observeFace.Client { return observeClient.NewEnvironment() }
			l := option.New()
			l.Containers = environment.Slice(
				prometheusConstant.LokiContainerEnvironment,
			)
			l.Exclude = environment.Slice(
				prometheusConstant.LokiExcludeEnvironment,
			)
			o := gobserve.New(
				c,
				l,
				amtool.ConfigurationDirectory(system.Home()),
				terminal.New(s),
			)
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, gobserveConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
