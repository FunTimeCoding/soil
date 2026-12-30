package base

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/face"
)

func (s *Server) WithVault(c *mock_client.Client) *Server {
	s.option.Vault = func() face.Client { return c }
	s.option.VaultAuthority = constant.FixtureClusterAuthority

	return s
}
