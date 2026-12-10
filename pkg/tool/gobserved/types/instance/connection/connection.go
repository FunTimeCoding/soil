package connection

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance/endpoint"

type Connection struct {
	endpoint.Endpoint `yaml:",inline"`
	User              string            `yaml:"user"`
	Password          string            `yaml:"password"`
	Link              endpoint.Endpoint `yaml:"link"`
}
