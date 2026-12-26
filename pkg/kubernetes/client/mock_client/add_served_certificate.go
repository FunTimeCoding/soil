package mock_client

import "github.com/funtimecoding/soil/pkg/kubernetes/types/custom/certificate"

func (c *Client) AddServedCertificate(
	namespace string,
	name string,
	secret string,
	hosts ...string,
) {
	v := certificate.New(namespace, name, "")
	v.Secret = secret
	v.Hosts = hosts
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.certificates = append(c.certificates, v)
}
