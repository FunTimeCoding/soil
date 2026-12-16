package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"time"
)

type Client interface {
	face.Reachable
	Address() string
	ListPlacements(
		x context.Context,
		place string,
		source string,
		packageName string,
	) ([]client.Placement, error)
	ListPlaces(x context.Context) ([]client.Place, error)
	ListSightings(
		x context.Context,
		place string,
		unclaimed bool,
	) ([]client.Sighting, error)
	ListPresences(x context.Context) ([]client.Presence, error)
	ListDependencies(
		x context.Context,
		place string,
	) ([]client.Dependency, error)
	AnnouncePresence(
		x context.Context,
		place string,
		state string,
		since time.Time,
	) error
	Close()
}
