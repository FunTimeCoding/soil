package constant

import "time"

const (
	ModelContextGreetTool     = "greet"
	ModelContextNameParameter = "name"
	ModelContextTestToken     = "alfa"

	ModelContextConfigurationFile = ".mcp.json"
	ExpansionDefault              = ":-"

	ModelContextToolPrefix    = "mcp__"
	ModelContextToolSeparator = "__"

	CredentialRejected = "%s rejected the credential: %d %s"
)

const (
	ParameterBody       = "body"
	ParameterIdentifier = "identifier"
	ParameterKey        = "key"
	ParameterLimit      = "limit"
	ParameterOffset     = "offset"
	ParameterMessage    = "message"
	ParameterName       = "name"
	ParameterQuery      = "query"
	ParameterRaw        = "raw"
	ParameterTitle      = "title"
	ParameterUnfiltered = "unfiltered"
)

const (
	MarkIdentifierKey = "identifier"

	MarkReadmeDocument = "docs://readme"

	MarkUserPrefix = "user://"

	MarkProfileSuffix = "/profile"
)

const ModelContextAddress = ":10080"
const ModelContextSessionIdle = time.Hour
const NoSession = "no model context session on the request"
