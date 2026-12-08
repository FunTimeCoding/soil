package argument

type RemoveSecretKey struct {
	Path string `json:"path"`
	Key  string `json:"key"`
}
