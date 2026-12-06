package flow_tester

import (
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/url"
)

func LogoutForm(
	clientIdentifier string,
	back string,
) url.Values {
	return url.Values{
		webConstant.ClientIdentifierParameter:  {clientIdentifier},
		webConstant.PostLogoutLocatorParameter: {back},
	}
}
