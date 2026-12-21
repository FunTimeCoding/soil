package cleaner

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/external/tab_tracker"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/whitelist"
)

type Service struct {
	client    face.LadybirdClient
	guard     *peer.Guard
	whitelist *whitelist.Service
	tabs      *tab_tracker.Tracker
}
