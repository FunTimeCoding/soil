package main

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie"
	"github.com/funtimecoding/soil/pkg/errors/sentry"
	sentryFace "github.com/funtimecoding/soil/pkg/errors/sentry/face"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	kubernetesFace "github.com/funtimecoding/soil/pkg/kubernetes/face"
	"github.com/funtimecoding/soil/pkg/prometheus"
	"github.com/funtimecoding/soil/pkg/prometheus/amtool"
	"github.com/funtimecoding/soil/pkg/prometheus/check/loki/option"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/prometheus/loki"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/common"
	"github.com/funtimecoding/soil/pkg/tool/gobserve"
	gobserveConstant "github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	observeClient "github.com/funtimecoding/soil/pkg/tool/gobserved/client"
	observeFace "github.com/funtimecoding/soil/pkg/tool/gobserved/face"
)

func main() {
	s := instrument.NewCommandLine(gobserveConstant.Identity)
	defer func() { s.Flush(recover()) }()
	c := gobserve.NewClients()
	c.Alertmanager = func() face.AlertmanagerClient { return common.Alertmanager() }
	c.Prometheus = func() face.PrometheusClient { return prometheus.NewEnvironment() }
	c.Loki = func() *loki.Client { return loki.NewEnvironment(false) }
	c.Sentry = func() sentryFace.SentryClient { return sentry.NewEnvironment() }
	c.Kubernetes = func() kubernetesFace.KubernetesClient {
		return client.NewEnvironment()
	}
	c.Opsgenie = func() *opsgenie.Client { return common.Opsgenie() }
	c.Observe = func() observeFace.Client { return observeClient.NewEnvironment() }
	l := option.New()
	l.Namespaces = environment.Slice(
		prometheusConstant.LokiNamespaceEnvironment,
	)
	l.Exclude = environment.Slice(prometheusConstant.LokiExcludeEnvironment)
	o := gobserve.New(
		c,
		l,
		amtool.ConfigurationDirectory(system.Home()),
		terminal.New(s),
	)
	argument.CobraInstrument(o, s)
	argument.CobraStamp(o, gobserveConstant.Identity)
	argument.CobraExecute(o)
}
