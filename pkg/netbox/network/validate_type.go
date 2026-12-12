package network

import (
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"log"
	"slices"
)

func validateType(t netbox.BulkInterfaceRequestType) {
	if !slices.Contains(constant.InterfaceTypes, t) {
		log.Panicf("unexpected interface type: %s", t)
	}
}
