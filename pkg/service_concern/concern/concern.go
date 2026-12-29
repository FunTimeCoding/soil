package concern

import "time"

type Concern struct {
	Kind      string    `json:"kind"`
	Subject   string    `json:"subject"`
	Reason    string    `json:"reason"`
	StartTime time.Time `json:"start_time,omitzero"`
	Link      string    `json:"link,omitempty"`
}
