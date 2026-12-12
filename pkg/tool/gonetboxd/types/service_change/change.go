package service_change

type Change struct {
	Name               *string
	Protocol           *string
	Ports              *[]int32
	Addresses          *[]string
	Description        *string
	DomainNameOverride *string
}
