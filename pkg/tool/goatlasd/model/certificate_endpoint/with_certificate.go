package certificate_endpoint

func (e *Endpoint) WithCertificate(
	namespace string,
	name string,
) *Endpoint {
	e.CertificateNamespace = namespace
	e.Certificate = name

	return e
}
