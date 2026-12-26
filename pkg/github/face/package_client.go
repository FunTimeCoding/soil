package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/container"
	"github.com/funtimecoding/soil/pkg/github/image"
	"github.com/funtimecoding/soil/pkg/github/release"
	"github.com/google/go-github/v94/github"
)

type PackageClient interface {
	DeletePackageVersion(
		x context.Context,
		packageName string,
		versionIdentifier int64,
	) error
	DeleteTag(
		x context.Context,
		owner string,
		repository string,
		name string,
	) error
	MustDeletePackageVersion(
		x context.Context,
		packageName string,
		versionIdentifier int64,
	)
	MustDeleteTag(
		x context.Context,
		owner string,
		repository string,
		name string,
	)
	MustPackageVersions(
		x context.Context,
		packageName string,
	) []*image.Image
	MustPackages(
		x context.Context,
		user string,
	) []*container.Container
	MustReleases(
		x context.Context,
		namespace string,
		repository string,
	) []*release.Release
	MustTags(
		x context.Context,
		owner string,
		repository string,
	) []*github.RepositoryTag
	PackageVersions(
		x context.Context,
		packageName string,
	) ([]*image.Image, error)
	Packages(
		x context.Context,
		user string,
	) ([]*container.Container, error)
	Releases(
		x context.Context,
		namespace string,
		repository string,
	) ([]*release.Release, error)
	Tags(
		x context.Context,
		owner string,
		repository string,
	) ([]*github.RepositoryTag, error)
}
