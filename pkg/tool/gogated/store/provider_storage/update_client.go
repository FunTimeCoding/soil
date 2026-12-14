package provider_storage

import (
	"authelia.com/provider/oauth2"
	"context"
)

func (s *Storage) UpdateClient(
	_ context.Context,
	_ string,
	_ oauth2.Client,
) error {
	return oauth2.ErrRegistrationNotSupported
}
