package provider_storage

import (
	"authelia.com/provider/oauth2"
	"context"
)

func (s *Storage) CreateClient(
	_ context.Context,
	_ oauth2.Client,
) error {
	return oauth2.ErrRegistrationNotSupported
}
