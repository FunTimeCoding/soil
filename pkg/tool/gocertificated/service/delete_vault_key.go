package service

import "context"

func (s *Service) deleteVaultKey(
	x context.Context,
	identifier string,
) error {
	return s.vaultGuard.Write(
		x,
		func(y context.Context) error {
			return s.vault.DeleteAuthorityKey(y, identifier)
		},
	)
}
