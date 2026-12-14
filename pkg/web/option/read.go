package option

import (
	"github.com/funtimecoding/soil/pkg/argument"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/authorization/trust"
	"github.com/funtimecoding/soil/pkg/web/constant"
)

func (w *Web) Read(a *argument.Instance) {
	w.Address = a.Address()
	w.ServiceTokens = web.ServiceTokens()
	w.Issuer = environment.Optional(constant.AuthorizationIssuerEnvironment)
	w.Trust = trust.Environment()
}
