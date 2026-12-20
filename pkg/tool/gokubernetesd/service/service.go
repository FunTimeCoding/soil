package service

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/store"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/worker/forward_supervisor"
)

type Service struct {
	clusters map[string]*cluster_client.Client
	guards   map[string]*peer.Guard
	store    *store.Store
	forwards *forward_supervisor.Supervisor
	reporter face.Reporter
}
