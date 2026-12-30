package base

import (
	"github.com/funtimecoding/soil/pkg/openbao/face"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/option"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
	webFace "github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/unit/accepting_verifier"
)

func (s *Server) daemonOption() *option.Secret {
	result := option.New()
	result.Source = func() face.OpenbaoClient { return s.Source }
	result.AuthorityMount = constant.FixtureMount
	result.AuthorityVerifier = func() webFace.TokenVerifier {
		return accepting_verifier.New(
			constant.FixtureAccountToken,
			actor.NewService(constant.FixtureCaller),
		)
	}

	return result
}
