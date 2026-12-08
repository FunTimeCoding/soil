package configuration

import "github.com/funtimecoding/soil/pkg/vulnerability/types/acknowledgement"

type Configuration struct {
	Acknowledged []*acknowledgement.Acknowledgement `yaml:"acknowledged"`
}
