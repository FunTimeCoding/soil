package orphan_report

import "github.com/funtimecoding/soil/pkg/salt/types/dangling"

type Report struct {
	Summary          *Summary             `json:"summary"`
	Unreached        []string             `json:"unreached"`
	UnreachedFiles   []string             `json:"unreached_files"`
	Possible         []string             `json:"possible"`
	Missing          []string             `json:"missing"`
	DeadEnvironments []string             `json:"dead_environments"`
	DanglingStates   []*dangling.Dangling `json:"dangling_states"`
	DanglingFiles    []*dangling.Dangling `json:"dangling_files"`
}
