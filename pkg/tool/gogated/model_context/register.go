package model_context

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) register() {
	s.server.AddTool(
		mcp.NewTool(
			constant.ListClient,
			mcp.WithDescription(
				"List every registered OAuth client with its redirect locators, scopes, grant types and authentication method. Secrets are never returned.",
			),
		),
		mcp.NewTypedToolHandler(s.listClient),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.CreateClient,
			mcp.WithDescription(
				"Register a daemon or scheduled job as one client under its own identity name, with the grants its roles need: a redirect locator authenticates people (authorization_code and refresh_token, openid, offline, profile and email scopes), daemons to call give it the client_credentials grant, whose tokens name it as subject and open only those daemons. client_secret_post; the secret is returned once. For RFC 7591 dynamic registration with protocol defaults, POST /register instead.",
			),
			mcp.WithString(
				"name",
				mcp.Required(),
				mcp.Description("the daemon's identity name, e.g. goatlasd"),
			),
			mcp.WithString(
				"redirect_locator",
				mcp.Description(
					"Callback locator for authenticating people, normally https://<host>/callback; several separated by spaces",
				),
			),
			mcp.WithString(
				"audience",
				mcp.Description(
					"identity names of the daemons it may call, separated by spaces, e.g. gonetboxd gopnsensed",
				),
			),
			mcp.WithString(
				"scope",
				mcp.Description(
					"Space-separated scopes for authenticating people; defaults to 'openid offline profile email', which covers what soil's login client requests",
				),
			),
			mcp.WithBoolean(
				constant.PublicParameter,
				mcp.Description(
					"A client holding no secret, as a command-line tool: it authenticates people with PKCE, and its audience bounds the daemons an authenticated user's refresh may name, without the client_credentials grant",
				),
			),
		),
		mcp.NewTypedToolHandler(s.createClient),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.UpdateClient,
			mcp.WithDescription(
				"Change a registered client. Omitted fields are left untouched. Use this to conform a client created through RFC 7591 registration, whose protocol defaults differ from this fleet's.",
			),
			mcp.WithString(
				generativeConstant.ParameterIdentifier,
				mcp.Required(),
				mcp.Description("Client identifier"),
			),
			mcp.WithString(
				"redirect_locator",
				mcp.Description(
					"Replacement callback locators, space separated",
				),
			),
			mcp.WithString("scope", mcp.Description("Replacement scopes")),
			mcp.WithString(
				"grant_type",
				mcp.Description(
					"Replacement grant types, normally 'authorization_code refresh_token'",
				),
			),
			mcp.WithString(
				"response_type",
				mcp.Description("Replacement response types, normally 'code'"),
			),
			mcp.WithString(
				"token_endpoint_auth_method",
				mcp.Description(
					"Normally client_secret_post - the soil authorization client sends credentials in the form body",
				),
			),
			mcp.WithString(
				"audience",
				mcp.Description(
					"Replacement identity names of the daemons it may call, separated by spaces; also gives a confidential client the client_credentials grant, a public one keeps its login grants",
				),
			),
		),
		mcp.NewTypedToolHandler(s.updateClient),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.DeleteClient,
			mcp.WithDescription(
				"Remove a registered client permanently. The relying party can no longer sign anyone in.",
			),
			mcp.WithString(
				generativeConstant.ParameterIdentifier,
				mcp.Required(),
				mcp.Description("Client identifier"),
			),
		),
		mcp.NewTypedToolHandler(s.deleteClient),
	)
}
