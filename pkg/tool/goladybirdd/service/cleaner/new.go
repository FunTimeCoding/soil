package cleaner

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/whitelist"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/tab_map"
)

func New(
	c face.LadybirdClient,
	g *peer.Guard,
	w *whitelist.Service,
	m *tab_map.Map,
) *Service {
	return &Service{client: c, guard: g, whitelist: w, tabs: m}
}
