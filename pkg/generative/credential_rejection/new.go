package credential_rejection

func New(
	endpoint string,
	status int,
) *Rejection {
	return &Rejection{Endpoint: endpoint, Status: status}
}
