package model_context

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/mark/server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/cruise"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/decision_queue"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/event"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/label"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/memory"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/message"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/roster"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/search"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/seed_tracker"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/usage"
)

func New(
	rosterService *roster.Service,
	labelService *label.Service,
	messageService *message.Service,
	cruiseService *cruise.Service,
	eventService *event.Service,
	memoryService *memory.Service,
	usageService *usage.Service,
	searchService *search.Service,
	decisionService *decision_queue.Service,
	seedService *seed_tracker.Service,
	r face.Reporter,
	l *logger.Logger,
	t face.Recorder,
) *Server {
	result := &Server{
		server:    server.New(constant.Identity, r).WithRecorder(t).Server(),
		roster:    rosterService,
		label:     labelService,
		message:   messageService,
		cruise:    cruiseService,
		event:     eventService,
		memory:    memoryService,
		usage:     usageService,
		search:    searchService,
		decisions: decisionService,
		seeds:     seedService,
		reporter:  r,
		logger:    l,
		telemetry: t,
	}
	result.register()
	result.registerResources()

	return result
}
