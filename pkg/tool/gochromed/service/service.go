package service

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"sync"
)

type Service struct {
	chromium          face.ChromiumClient
	guard             *peer.Guard
	downloadDirectory string
	snapshotCache     map[string]map[string]int64
	mutex             sync.Mutex
}
