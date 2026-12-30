package web

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/cruise"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/decision_queue"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/event"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/label"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/message"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/roster"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/search"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/seed_tracker"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/session"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/transcript"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/usage"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"github.com/funtimecoding/soil/pkg/web/layout/navigation_item"
	"github.com/funtimecoding/soil/pkg/web/service_icon"
	"github.com/funtimecoding/soil/pkg/web/view"
)

func New(
	rosterService *roster.Service,
	sessionService *session.Service,
	labelService *label.Service,
	messageService *message.Service,
	cruiseService *cruise.Service,
	eventService *event.Service,
	transcriptService *transcript.Service,
	usageService *usage.Service,
	searchService *search.Service,
	decisionService *decision_queue.Service,
	seedService *seed_tracker.Service,
	n face.EventNotifier,
	f face.Reporter,
	memoryBase string,
) *Server {
	v := view.New(
		layout.New(
			constant.Identity,
			webConstant.ThemeHearth,
			service_icon.Crab,
		).
			WithStyle(
				join.Empty(
					constant.InlineStyle,
					webConstant.ChartStyle,
					constant.ConversationStyle,
				),
			).
			WithLiveEndpoint(webConstant.LivePath).
			WithItems(
				navigation_item.New(
					constant.SessionsPath,
					constant.SessionsTitle,
				),
				navigation_item.New(
					constant.DecisionSessionsPath,
					constant.DecisionSessionsTitle,
				),
				navigation_item.New(constant.SeedsPath, constant.SeedsTitle),
				navigation_item.New(
					constant.MessagesPath,
					constant.MessagesTitle,
				),
				navigation_item.New(
					constant.HistoryPath,
					constant.HistoryTitle,
				),
				navigation_item.New(
					constant.CoveragePath,
					constant.CoverageTitle,
				),
				navigation_item.New(
					constant.PermissionsPath,
					constant.PermissionsTitle,
				),
				navigation_item.New(constant.UsagePath, constant.UsageTitle),
				navigation_item.New(constant.StatusPath, constant.StatusTitle),
				navigation_item.NewExternal(
					constant.ConversationsPath,
					constant.ConversationsTitle,
				),
			),
	)

	return &Server{
		roster:     rosterService,
		session:    sessionService,
		label:      labelService,
		message:    messageService,
		cruise:     cruiseService,
		event:      eventService,
		transcript: transcriptService,
		usage:      usageService,
		search:     searchService,
		decisions:  decisionService,
		seeds:      seedService,
		reporter:   f,
		notifier:   n,
		view:       v,
		memoryBase: memoryBase,
	}
}
