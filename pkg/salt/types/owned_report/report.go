package owned_report

type Report struct {
	States  []string `json:"states"`
	Files   []string `json:"files"`
	Unknown []string `json:"unknown"`
}
