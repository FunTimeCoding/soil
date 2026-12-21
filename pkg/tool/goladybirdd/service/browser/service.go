package browser

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/peer"
	credentialFace "github.com/funtimecoding/soil/pkg/tool/gocredentiald/face"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/external/navigation_tracker"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/types/offer"
	"sync"
)

type Service struct {
	client            face.LadybirdClient
	guard             *peer.Guard
	navigation        *navigation_tracker.Tracker
	downloadDirectory string
	references        map[string]map[string]string
	credential        credentialFace.Client
	credentialGuard   *peer.Guard
	secret            string
	offers            map[string]*offer.Offer
	mutex             sync.Mutex
}
