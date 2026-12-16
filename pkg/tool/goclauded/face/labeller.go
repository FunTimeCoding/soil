package face

import "context"

type Labeller interface {
	ClaimLabel(
		x context.Context,
		sessionIdentifier string,
		key string,
		value string,
		from string,
	) (bool, error)
	AddLabel(
		x context.Context,
		sessionIdentifier string,
		key string,
		value string,
		from string,
	) error
	ReleaseLabel(
		x context.Context,
		sessionIdentifier string,
		key string,
		value string,
		from string,
	) (bool, error)
}
