package base

import (
	"github.com/funtimecoding/soil/pkg/gitlab/face"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/option"
	"strconv"
)

func (s *Server) daemonOption() *option.Certificate {
	result := option.New()
	result.LitePath = s.LitePath
	result.Project = strconv.Itoa(constant.FixtureProject)
	result.Branch = constant.PublishBranch
	result.AuthorityDirectory = constant.FixtureAuthorityDirectory
	result.SecretAuthority = constant.FixtureClusterAuthority
	result.SecretPath = constant.FixtureSecretPath
	result.Forge = func() face.GitLabClient { return s.Forge }
	result.Clock = s.clock

	return result
}
