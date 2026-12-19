package model_context

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerCertificates() {
	s.server.AddTool(
		mcp.NewTool(
			constant.ListCertificates,
			mcp.WithDescription(
				"List issued certificates, newest expiry last. Use expiry_cutoff to find what needs renewing.",
			),
			mcp.WithString(
				constant.AuthorityParameter,
				mcp.Description("Only certificates issued by this authority."),
			),
			mcp.WithString(
				constant.KindParameter,
				mcp.Description(
					"root, intermediate, server, client or code-signing.",
				),
			),
			mcp.WithString(
				constant.ExpiryCutoffParameter,
				mcp.Description(
					"Only certificates expiring before this RFC3339 timestamp.",
				),
			),
			mcp.WithBoolean(
				constant.RevokedParameter,
				mcp.Description(
					"true for revoked certificates only, false for unrevoked only; leave out for both.",
				),
			),
			mcp.WithNumber(
				generativeConstant.ParameterLimit,
				mcp.Description("Maximum number of results."),
			),
		),
		mcp.NewTypedToolHandler(s.listCertificates),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.GetCertificate,
			mcp.WithDescription("Inspect one certificate by serial."),
			mcp.WithString(
				constant.SerialParameter,
				mcp.Required(),
				mcp.Description("Hexadecimal serial."),
			),
		),
		mcp.NewTypedToolHandler(s.getCertificate),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.CheckCertificate,
			mcp.WithDescription(
				"Connect to an endpoint from this daemon and read the certificate chain it serves: each certificate's names, validity and fingerprint, whether the public roots and whether this authority's chain verify it, and the record when this authority issued it. A server that cannot be reached or upgraded is reported in failure.",
			),
			mcp.WithString(
				constant.HostParameter,
				mcp.Required(),
				mcp.Description("A name or an address."),
			),
			mcp.WithNumber(
				constant.PortParameter,
				mcp.Description("The TCP port (default: 443)."),
			),
			mcp.WithString(
				constant.ServerNameParameter,
				mcp.Description(
					"The name sent and verified (default: the host).",
				),
			),
			mcp.WithString(
				constant.UpgradeParameter,
				mcp.Description(
					"smtp or postgres to upgrade a plain connection first; empty for TLS from the start.",
				),
			),
		),
		mcp.NewTypedToolHandler(s.checkCertificate),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.RevokeCertificate,
			mcp.WithDescription(
				"Revoke a certificate. The record is kept and appears in the revocation list of its issuer.",
			),
			mcp.WithString(
				constant.SerialParameter,
				mcp.Required(),
				mcp.Description("Hexadecimal serial."),
			),
		),
		mcp.NewTypedToolHandler(s.revokeCertificate),
	)
}
