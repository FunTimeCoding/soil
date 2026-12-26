package mock_client

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"sync"
	"time"
)

type Client struct {
	WorkloadList            []client.Workload
	HostList                []client.Host
	LeaseList               []client.Lease
	PowerStateList          []client.PowerState
	DependencyList          []client.Dependency
	CertificateEndpointList []client.CertificateEndpoint
	Failure                 error
	Closed                  int
	announced               []client.PowerState
	delay                   time.Duration
	mutex                   sync.Mutex
}
