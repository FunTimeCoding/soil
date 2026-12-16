package mock_client

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"sync"
	"time"
)

type Client struct {
	PlacementList  []client.Placement
	PlaceList      []client.Place
	SightingList   []client.Sighting
	PresenceList   []client.Presence
	DependencyList []client.Dependency
	Failure        error
	Closed         int
	announced      []client.Presence
	delay          time.Duration
	mutex          sync.Mutex
}
