package certificate_endpoint

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"

func (Endpoint) TableName() string {
	return constant.CertificateEndpointTable
}
