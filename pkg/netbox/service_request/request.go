package service_request

type Request struct {
	ParentType         string
	ParentIdentifier   int64
	Name               string
	Protocol           string
	Ports              []int32
	Addresses          []int64
	Description        string
	DomainNameOverride string
}
