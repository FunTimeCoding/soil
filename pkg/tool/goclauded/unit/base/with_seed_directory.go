package base

func WithSeedDirectory(directory string) Option {
	return func(s *setup) {
		s.seedDirectory = directory
	}
}
