package provider_storage

import (
	"authelia.com/provider/oauth2"
	"context"
)

func (s *Storage) DeleteClient(
	_ context.Context,
	_ string,
) error {
	return oauth2.ErrRegistrationNotSupported
}
