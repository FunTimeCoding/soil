package record

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/material"
)

func New(
	kind constant.CertificateKind,
	name string,
	m *material.Material,
) *Record {
	r := Stub()
	r.Serial = m.Certificate.SerialNumber.Text(constant.SerialBase)
	r.Kind = string(kind)
	r.Name = name
	r.CommonName = m.Certificate.Subject.CommonName
	r.Certificate = string(text_armor.MarshalCertificate(m.Certificate))
	r.Start = m.Certificate.NotBefore
	r.End = m.Certificate.NotAfter

	if constant.AuthorityKind[kind] && m.Key != nil {
		r.Key = string(text_armor.MarshalKey(m.Key))
	}

	return r
}
