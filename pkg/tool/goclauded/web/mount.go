package web

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/route"
)

func (s *Server) Mount(g *guard.Mux) {
	s.view.Mount(g)
	item := "/{identifier}"
	edit := join.Empty(item, stringsConstant.Slash, constant.EditAction)
	pulse := join.Empty(item, stringsConstant.Slash, constant.PulseAction)
	toggle := join.Empty(item, stringsConstant.Slash, constant.ToggleAction)
	remove := join.Empty(item, stringsConstant.Slash, constant.DeleteAction)
	open := join.Empty(stringsConstant.Slash, constant.OpenAction)
	closing := join.Empty(stringsConstant.Slash, constant.CloseAction)
	g.Open(route.Get(webConstant.RootPattern), s.dashboard)
	g.OpenMount(route.Get(webConstant.LivePath), s.live())
	g.Token(route.Get(constant.EventStreamPath), s.eventStream())
	g.Open(route.Get(constant.SessionsPath), s.sessionsPage)
	g.Open(route.Get(constant.SessionsPath, item), s.sessionDetailPage)
	g.Open(route.Get(constant.SessionsPath, edit), s.sessionEditForm)
	g.Open(route.Post(constant.SessionsPath, edit), s.sessionEditSubmit)
	g.Open(route.Post(constant.SessionsPath, pulse), s.sessionPulseSubmit)
	g.Open(route.Post(constant.SessionsPath, toggle), s.sessionToggleSubmit)
	g.Open(route.Post(constant.SessionsPath, remove), s.sessionDeleteAction)
	g.Open(route.Get(constant.DecisionSessionsPath), s.decisionSessions)
	g.Open(route.Get(constant.DecisionSessionPath), s.decisionSession)
	g.Open(route.Get(constant.DecisionCountersPath), s.decisionCounters)
	g.Open(route.Get(constant.DecisionPath), s.decision)
	g.Open(route.Post(constant.DecidePath), s.decide)
	g.Open(route.Post(constant.DismissPath), s.dismiss)
	g.Open(route.Post(constant.ReplyPath), s.reply)
	g.Open(route.Get(constant.SeedsPath), s.seedsPage)
	g.Open(route.Post(constant.SeedReorderPath), s.seedReorder)
	g.Open(route.Get(constant.ActivityPath), s.activityPage)
	g.Open(route.Get(constant.CoveragePath), s.coveragePage)
	g.Open(route.Get(constant.CoveragePath, open), s.coverageOpen)
	g.Open(route.Get(constant.CoveragePath, closing), s.coverageClose)
	g.Open(route.Get(constant.PermissionsPath), s.permissionsPage)
	g.Open(route.Get(constant.PermissionsPath, open), s.permissionOpen)
	g.Open(route.Get(constant.PermissionsPath, closing), s.permissionClose)
	g.Open(route.Get(constant.StatusPath), s.statusPage)
	g.Open(route.Get(constant.UsagePath), s.usagePage)
	g.Open(route.Get(constant.MessagesPath), s.messagesPage)
	g.Open(route.Get(constant.HistoryPath), s.historyPage)
	g.Open(route.Get(constant.HistoryPath, item), s.historyRow)
	g.Open(route.Get(constant.HistoryPath, edit), s.historyEditForm)
	g.Open(route.Post(constant.HistoryPath, edit), s.historyEditSubmit)
	sidebar := join.Empty(stringsConstant.Slash, constant.SidebarAction)
	search := join.Empty(stringsConstant.Slash, constant.SearchAction)
	hits := join.Empty(item, stringsConstant.Slash, constant.HitsAction)
	g.Open(route.Get(constant.ConversationsPath), s.conversationsPage)
	g.Open(
		route.Get(constant.ConversationsPath, sidebar),
		s.conversationSidebar,
	)
	g.Open(route.Get(constant.ConversationsPath, search), s.conversationSearch)
	g.Open(route.Get(constant.ConversationsPath, hits), s.conversationHits)
	g.Open(route.Get(constant.ConversationsPath, edit), s.conversationEditForm)
	g.Open(
		route.Post(constant.ConversationsPath, edit),
		s.conversationEditSubmit,
	)
	g.Open(route.Get(constant.ConversationsPath, item), s.conversationPanel)
}
