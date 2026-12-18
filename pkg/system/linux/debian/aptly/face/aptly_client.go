package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
)

type AptlyClient interface {
	face.Reachable
	AddToRepository(
		x context.Context,
		repository string,
		directory string,
		force bool,
	) error
	Close()
	LatestVersion(
		x context.Context,
		repository string,
		name string,
	) (string, error)
	Packages(x context.Context, repository string) ([]string, error)
	PublishRepository(
		x context.Context,
		repositoryName string,
		distribution string,
		architectures []string,
		passphraseFile string,
	) error
	Upload(
		x context.Context,
		directory string,
		filePath string,
	) error
	UpdatePublish(
		x context.Context,
		distribution string,
		passphraseFile string,
	) error
	Versions(
		x context.Context,
		repository string,
		name string,
	) ([]string, error)
}
