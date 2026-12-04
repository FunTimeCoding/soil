package chain

import "github.com/funtimecoding/soil/pkg/salt/types/silent_edge"

type Chain struct {
	Environment string              `json:"environment"`
	Target      string              `json:"target"`
	Live        bool                `json:"live"`
	Idle        bool                `json:"idle,omitzero"`
	States      []string            `json:"states"`
	NeverFires  []*silent_edge.Edge `json:"never_fires,omitempty"`
	Fails       []string            `json:"fails,omitempty"`
}
