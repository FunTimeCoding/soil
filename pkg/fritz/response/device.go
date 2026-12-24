package response

type Device struct {
	Model         string `xml:"Body>GetInfoResponse>NewModelName"`
	Software      string `xml:"Body>GetInfoResponse>NewSoftwareVersion"`
	UptimeSeconds int    `xml:"Body>GetInfoResponse>NewUpTime"`
}
