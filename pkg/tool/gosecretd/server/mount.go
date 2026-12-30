package server

import (
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func (s *Server) Mount(g *guard.Mux) {
	g.TokenMount(webConstant.InterfacePath, s.interfaceTree)

	if s.verifier != nil {
		g.AccountMount(constant.AuthorityPath, s.verifier, s.interfaceTree)
	}
}
