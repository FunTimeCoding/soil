package netbox

import (
	"github.com/funtimecoding/soil/pkg/netbox/cache"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
	"github.com/prometheus/client_golang/prometheus"
)

type Client struct {
	client   *netbox.APIClient
	base     *locator.Locator
	cache    *cache.Cache
	verbose  bool
	observer prometheus.ObserverVec
	pool     *pool.Pool
}
