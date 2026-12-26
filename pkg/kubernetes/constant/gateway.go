package constant

import "k8s.io/apimachinery/pkg/runtime/schema"

const (
	GatewayGroup         = "gateway.networking.k8s.io"
	GatewayVersion       = "v1"
	GatewayResource      = "gateways"
	GatewayRouteResource = "httproutes"

	ListenersField            = "listeners"
	ListenerHostField         = "hostname"
	ListenerPortField         = "port"
	ListenerCertificateField  = "tls"
	CertificateReferenceField = "certificateRefs"
	RouteHostsField           = "hostnames"
	ParentReferencesField     = "parentRefs"
	SectionField              = "sectionName"
	NameField                 = "name"
	NamespaceField            = "namespace"
	CertificateHostsField     = "dnsNames"
	CertificateSecretField    = "secretName"
)

var (
	GatewayGVR = schema.GroupVersionResource{
		Group:    GatewayGroup,
		Version:  GatewayVersion,
		Resource: GatewayResource,
	}
	GatewayRouteGVR = schema.GroupVersionResource{
		Group:    GatewayGroup,
		Version:  GatewayVersion,
		Resource: GatewayRouteResource,
	}
)
