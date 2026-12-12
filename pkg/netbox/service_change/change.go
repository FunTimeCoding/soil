package service_change

type Change struct {
	Name               *string
	Protocol           *string
	Ports              *[]int32
	Addresses          *[]int64
	Description        *string
	DomainNameOverride *string
}
