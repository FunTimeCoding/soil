package argument

type CreateSilence struct {
	Alert    string `json:"alert"`
	Matchers string `json:"matchers"`
	Comment  string `json:"comment"`
	Duration string `json:"duration"`
}
