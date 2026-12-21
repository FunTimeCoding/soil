package browser

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/external/navigation_tracker"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/types/offer"
)

func New(
	c face.LadybirdClient,
	g *peer.Guard,
	w *navigation_tracker.Tracker,
	downloadDirectory string,
) *Service {
	return &Service{
		client:            c,
		guard:             g,
		navigation:        w,
		downloadDirectory: downloadDirectory,
		references:        make(map[string]map[string]string),
		offers:            make(map[string]*offer.Offer),
	}
}
