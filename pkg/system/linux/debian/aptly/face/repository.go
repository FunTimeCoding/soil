package face

import "context"

type Repository interface {
	Versions(
		x context.Context,
		repository string,
		name string,
	) ([]string, error)
	LatestVersion(
		x context.Context,
		repository string,
		name string,
	) (string, error)
}
