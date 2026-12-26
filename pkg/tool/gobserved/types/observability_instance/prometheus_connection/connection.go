package prometheus_connection

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance/connection"

type Connection struct {
	connection.Connection `yaml:",inline"`
	Own                   []string `yaml:"own"`
	Favourites            []string `yaml:"favourites"`
}
