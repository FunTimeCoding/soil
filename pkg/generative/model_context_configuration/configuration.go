package model_context_configuration

type Configuration struct {
	Servers map[string]*Server `json:"mcpServers"`
}
