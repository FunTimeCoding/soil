package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_check"
)

type Client interface {
	ListAuthorities(x context.Context) ([]client.AuthorityResponse, error)
	Authority(
		x context.Context,
		name string,
	) (*client.AuthorityResponse, error)
	RegisterRoot(
		x context.Context,
		certificate string,
	) (*client.AuthorityResponse, error)
	ListAuthorityRequests(
		x context.Context,
	) ([]client.AuthorityRequestResponse, error)
	RequestAuthority(
		x context.Context,
		b client.PostAuthorityRequestJSONRequestBody,
	) (*client.AuthorityRequestResponse, error)
	CompleteAuthority(
		x context.Context,
		name string,
		certificate string,
	) (*client.AuthorityResponse, error)
	DiscardAuthorityRequest(
		x context.Context,
		name string,
	) error
	CheckCertificate(
		x context.Context,
		p *client.GetCheckParams,
	) (*certificate_check.Check, error)
	Address() string
	Reachable(x context.Context) error
	Close()
}
