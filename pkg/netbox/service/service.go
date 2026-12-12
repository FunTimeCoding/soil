package service

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Service struct {
	Identifier         int64
	Name               string
	Protocol           string
	Ports              []int32
	ParentType         string
	Parent             string
	Addresses          []string
	Description        string
	DomainNameOverride string
	Raw                *netbox.Service
}
