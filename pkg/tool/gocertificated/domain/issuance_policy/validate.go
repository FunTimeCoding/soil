package issuance_policy

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/distinguished_name"
)

func (p *Policy) Validate(n *distinguished_name.Name) error {
	if n.CommonName == "" {
		return validation.New(constant.FieldRequired, constant.CommonNameLabel)
	}

	if p.RequireCountry && n.Country == "" {
		return validation.New(constant.FieldRequired, constant.CountryLabel)
	}

	if p.RequireProvince && n.Province == "" {
		return validation.New(constant.FieldRequired, constant.ProvinceLabel)
	}

	if p.RequireOrganization && n.Organization == "" {
		return validation.New(
			constant.FieldRequired,
			constant.OrganizationLabel,
		)
	}

	return nil
}
