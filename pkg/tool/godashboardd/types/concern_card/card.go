package concern_card

import "github.com/funtimecoding/soil/pkg/service_concern/concern"

type Card struct {
	Service  string
	Kind     string
	Page     string
	Concerns []*concern.Concern
	Reason   string
}
