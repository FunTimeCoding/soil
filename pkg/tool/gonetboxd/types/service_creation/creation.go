package service_creation

type Creation struct {
	Device             string
	VirtualMachine     string
	Name               string
	Protocol           string
	Ports              []int32
	Addresses          []string
	Description        string
	DomainNameOverride string
}
