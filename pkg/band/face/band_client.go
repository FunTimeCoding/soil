package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band/response"
)

type BandClient interface {
	GeneralSettings(x context.Context) (*response.GeneralSettings, error)
	Setup(x context.Context) (*response.Setup, error)
	ScreenSettings(x context.Context) (*response.ScreenSettings, error)
	Redirection(x context.Context) (*response.Redirection, error)
	ScreenService(x context.Context) (*response.ScreenService, error)
	Consent(x context.Context) (*response.Consent, error)
	PowerState(x context.Context) (*response.PowerState, error)
	RequestPowerState(
		x context.Context,
		state int,
	) error
	EnableListener(x context.Context) error
	EnableScreenService(x context.Context) error
	Reachable(x context.Context) error
	Close()
}
