package register_client

type Request struct {
	Name                    string
	RedirectLocators        []string
	GrantTypes              []string
	ResponseTypes           []string
	Scopes                  []string
	Audiences               []string
	TokenEndpointAuthMethod string
}
