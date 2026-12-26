package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/utilization"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/utilization/credential"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/instrument"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/goclauded"
	goclaudedConstant "github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/external/transcript_cache"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/external/transcript_sweep"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/face"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/option"
	gomemorydConstant "github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
)

func main() {
	interrupt.RunDaemon(
		func(x context.Context) {
			s := instrument.New(x, goclaudedConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(goclaudedConstant.Identity)
			a.Web()
			a.Lite()
			a.Metric()
			a.Parse()
			o := option.New()
			o.Metric.Address = a.MetricAddress()
			o.Read(a)
			o.LitePath = a.GetString(argumentConstant.Lite)
			o.SessionExportDirectory = environment.Required(
				goclaudedConstant.SessionExportDirectoryEnvironment,
			)
			o.CoverageRoot = environment.Fallback(
				goclaudedConstant.CoverageRootEnvironment,
				soil.CurrentDirectory,
			)
			o.Home = system.Home()
			o.Sources = func() []string {
				return transcript_sweep.SourceDirectories(o.Home)
			}
			o.Credential = func(y context.Context) *credential.Credential {
				return utilization.ReadCredential(y, o.Home)
			}
			o.MemoryBase = join.Empty(
				"http://",
				environment.Required(gomemorydConstant.HostEnvironment),
				":",
				environment.Required(gomemorydConstant.PortEnvironment),
				"/memories/",
			)
			o.Harbor = claude.New(o.Home).Base()
			o.Claude = func() face.ClaudeSource {
				return transcript_cache.New(claude.New(o.Home))
			}

			if environment.Exists(goclaudedConstant.SeedDirectoryEnvironment) {
				o.SeedDirectory = system.ResolvePath(
					system.WorkDirectory(),
					environment.Required(
						goclaudedConstant.SeedDirectoryEnvironment,
					),
				)
			}

			o.ChannelAlways = environment.Exists(
				goclaudedConstant.ChannelAlwaysEnvironment,
			)
			o.MonitorUsage = environment.Exists(
				goclaudedConstant.MonitorUsageEnvironment,
			) &&
				!environment.Exists(goclaudedConstant.UsageEndpointEnvironment)
			o.UtilizationFallback = utilization.Supported() &&
				(environment.Exists(generativeConstant.AnthropicBaseLinkEnvironment) ||
					environment.Exists(goclaudedConstant.UsageEndpointEnvironment))
			goclauded.Run(x, o, s)
		},
	)
}
