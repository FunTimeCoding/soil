package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/code"
	"github.com/funtimecoding/soil/pkg/github/repository"
	"github.com/google/go-github/v94/github"
)

type RepositoryClient interface {
	MustRepositories(
		x context.Context,
		owner string,
	) []*github.Repository
	MustSearchRepository(
		x context.Context,
		query string,
		a ...any,
	) []*repository.Repository
	Repositories(
		x context.Context,
		owner string,
	) ([]*github.Repository, error)
	SearchCode(
		x context.Context,
		query string,
		a ...any,
	) ([]*code.Code, error)
	SearchRepository(
		x context.Context,
		query string,
		a ...any,
	) ([]*repository.Repository, error)
}
