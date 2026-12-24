package option

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
	soilFace "github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/utilization/credential"
	generative "github.com/funtimecoding/soil/pkg/generative/face"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/face"
	memoryd "github.com/funtimecoding/soil/pkg/tool/gomemoryd/face"
	queryd "github.com/funtimecoding/soil/pkg/tool/goqueryd/face"
	"github.com/funtimecoding/soil/pkg/web/option"
	"time"
)

type Option struct {
	option.Web
	Metric                 option.Web
	LitePath               string
	SessionExportDirectory string
	CoverageRoot           string
	Home                   string
	MemoryBase             string
	Harbor                 string
	SeedDirectory          string
	MonitorUsage           bool
	UtilizationFallback    bool
	ChannelAlways          bool
	ChannelHold            time.Duration
	Clock                  func() time.Time
	Claude                 func() face.ClaudeSource
	Memory                 func() memoryd.Client
	Query                  func() queryd.Client
	Notifier               func() soilFace.EventNotifier
	Browser                func() *chromium.Client
	Sources                func() []string
	Utilization            func() generative.AnthropicClient
	Credential             func(x context.Context) *credential.Credential
}
