package web

import (
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/route"
)

func (s *Server) Mount(g *guard.Mux) {
	guild := "/{guild}"
	channel := "/{guild}/channels/{channel}"
	s.view.Mount(g)
	g.Open(route.Get(webConstant.RootPattern), s.root)
	g.Open(route.Get(constant.GuildsPath, guild), s.guildPage)
	g.Open(route.Get(constant.GuildsPath, channel), s.channelPage)
	g.Open(
		route.Post(constant.GuildsPath, channel, constant.MessagesPart),
		s.postMessage,
	)
}
