package record

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/material"
)

func (r *Record) Material() *material.Material {
	c := text_armor.DecodeCertificate([]byte(r.Certificate))

	if r.Key == "" {
		return material.New(c, nil)
	}

	return material.New(c, text_armor.DecodeKey([]byte(r.Key)))
}
