package constant

const (
	SourceGateway = "gateway"

	CertificateEndpointTable = "certificate_endpoint"
	CertificateEndpointIndex = "create unique index if not exists certificate_endpoint_target on certificate_endpoint (source, target, port)"
	CertificateEndpointOrder = "target, port"

	CertificateEndpointsMetric = "atlas_certificate_endpoints"
	CertificateEndpointsHelp   = "Endpoints presenting a certificate a source reported in its last cycle"

	WildcardPrefix           = "*."
	UntargetedListenerFormat = "listener %s/%s %s has no name to dial: %q\n"
	ListCertificateEndpoints = "list_certificate_endpoints"
)
