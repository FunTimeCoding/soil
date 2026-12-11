package service

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/peer"
)

func New(
	c face.ChromiumClient,
	g *peer.Guard,
	downloadDirectory string,
) *Service {
	return &Service{
		chromium:          c,
		guard:             g,
		downloadDirectory: downloadDirectory,
		snapshotCache:     make(map[string]map[string]int64),
	}
}
