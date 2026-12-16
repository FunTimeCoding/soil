package error_response

type Error struct {
	Error  string  `json:"error"`
	Class  *string `json:"class,omitempty"`
	Remedy *string `json:"remedy,omitempty"`
}
