package option

import "github.com/funtimecoding/soil/pkg/tool/gomonitord/face"

type Monitor struct {
	Once       bool
	Connect    bool
	DryRun     bool
	Parallel   bool
	Auto       bool
	Collectors []string
	LogPath    string
	User       string
	Hostname   string
	Monitor    func() face.Client
}
