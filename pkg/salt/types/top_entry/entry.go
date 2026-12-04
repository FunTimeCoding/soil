package top_entry

import "github.com/funtimecoding/soil/pkg/salt/types/guard"

type Entry struct {
	Environment string         `json:"environment"`
	Target      string         `json:"target"`
	Match       string         `json:"match"`
	State       string         `json:"state"`
	Live        bool           `json:"live"`
	Guards      []*guard.Guard `json:"-"`
}
