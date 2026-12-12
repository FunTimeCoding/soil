package alert

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func (s *Service) author(x context.Context) string {
	a := guard.Actor(x, "")

	if a.Identifier == "" {
		return constant.Identity.Name()
	}

	if a.Kind != webConstant.ActorKindUser {
		return a.Identifier
	}

	return s.userName(x, a.Identifier)
}
