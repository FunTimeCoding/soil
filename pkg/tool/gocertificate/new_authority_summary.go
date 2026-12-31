package gocertificate

import "github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"

func newAuthoritySummary(v *client.AuthorityResponse) *AuthoritySummary {
	result := &AuthoritySummary{
		Name:       v.Name,
		Kind:       string(v.Kind),
		CommonName: v.CommonName,
		KeyPlace:   string(v.KeyPlace),
		End:        day(v.NotAfter),
	}

	if v.PermittedDomain != nil {
		result.PermittedDomain = *v.PermittedDomain
	}

	return result
}
