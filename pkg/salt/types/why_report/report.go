package why_report

import "github.com/funtimecoding/soil/pkg/salt/types/chain"

type Report struct {
	State   string         `json:"state"`
	Status  string         `json:"status"`
	Minions *int           `json:"minions,omitempty"`
	Chains  []*chain.Chain `json:"chains"`
}
