package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"gografana",
	"Grafana dashboards CLI - what git holds beside what Grafana holds",
	"gografana [command]",
)

const (
	InstanceFlag  = "instance"
	InstanceUsage = "Inventory instance whose Grafana to read; optional where one instance has a Grafana"
)
