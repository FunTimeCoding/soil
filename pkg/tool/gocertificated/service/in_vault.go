package service

func (s *Service) inVault(name string) bool {
	return s.vault != nil && s.vaultAuthority == name
}
