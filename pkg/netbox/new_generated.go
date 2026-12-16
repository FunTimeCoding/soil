package netbox

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func newGenerated(
	host string,
	token string,
) *netbox.APIClient {
	c := netbox.NewConfiguration()
	c.Servers[0].URL = host
	c.AddDefaultHeader(
		webConstant.AuthorizationHeader,
		fmt.Sprintf(constant.TokenFormat, token),
	)
	c.AddDefaultHeader(webConstant.AcceptLanguageHeader, constant.LanguageValue)

	return netbox.NewAPIClient(c)
}
