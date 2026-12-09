package downstream_instance

type Instance struct {
	Name     string `yaml:"name"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Insecure bool   `yaml:"insecure"`
	Token    string `yaml:"token"`
}
