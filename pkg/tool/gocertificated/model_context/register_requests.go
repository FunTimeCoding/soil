package model_context

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerRequests() {
	s.server.AddTool(
		mcp.NewTool(
			constant.ListAuthorityRequests,
			mcp.WithDescription(
				"List the open requests for intermediates, each waiting for the root's signature.",
			),
		),
		mcp.NewTypedToolHandler(s.listAuthorityRequests),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.RequestAuthority,
			mcp.WithDescription(
				"Open a request for an intermediate whose key is held elsewhere or in the vault. It waits until complete_authority brings the certificate the root signed. An authority of that name stays live meanwhile.",
			),
			mcp.WithString(
				generativeConstant.ParameterName,
				mcp.Required(),
				mcp.Description("Short slug identifying the authority."),
			),
			mcp.WithString(
				constant.RequestParameter,
				mcp.Description(
					"The armored signing request. Its common name becomes the authority's. Leave it out for the authority whose key lives in the vault, which makes the request.",
				),
			),
			mcp.WithString(
				constant.CommonNameParameter,
				mcp.Description(
					"Subject common name, only without a signing request.",
				),
			),
			mcp.WithArray(
				constant.DomainParameter,
				mcp.Required(),
				mcp.Description(
					"Permitted DNS subtrees, within the root's own.",
				),
			),
			mcp.WithArray(
				constant.AddressParameter,
				mcp.Description(
					"Permitted address ranges in CIDR notation, within the root's own.",
				),
			),
			mcp.WithArray(
				constant.PermittedKindParameter,
				mcp.Description(
					"Leaf kinds it issues - server, client, code-signing. Absent, it issues every leaf kind.",
				),
			),
			mcp.WithNumber(
				constant.ValidYearParameter,
				mcp.Description("Validity in years (default 10)."),
			),
		),
		mcp.NewTypedToolHandler(s.requestAuthority),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.CompleteAuthority,
			mcp.WithDescription(
				"Complete an open request with the certificate the root signed for it. It must fit the request's key, name and constraints exactly. A live authority of that name is revoked in the same write.",
			),
			mcp.WithString(
				generativeConstant.ParameterName,
				mcp.Required(),
				mcp.Description("Slug of the open request."),
			),
			mcp.WithString(
				constant.CertificateParameter,
				mcp.Required(),
				mcp.Description(
					"The signed certificate, armored, and nothing else.",
				),
			),
		),
		mcp.NewTypedToolHandler(s.completeAuthority),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.DiscardAuthorityRequest,
			mcp.WithDescription("Discard an open request without a signature."),
			mcp.WithString(
				generativeConstant.ParameterName,
				mcp.Required(),
				mcp.Description("Slug of the open request."),
			),
		),
		mcp.NewTypedToolHandler(s.discardAuthorityRequest),
	)
}
