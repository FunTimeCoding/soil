package constant

const (
	FixtureChallenge = `Digest realm="F!Box SOAP-Auth", nonce="5B2E3A1C9D8F7E60", qop="auth"`
	FixtureDevice    = `<?xml version="1.0"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:GetInfoResponse xmlns:u="urn:dslforum-org:service:DeviceInfo:1"><NewModelName>FRITZ!Box 7590</NewModelName><NewSoftwareVersion>154.08.01</NewSoftwareVersion><NewUpTime>86400</NewUpTime></u:GetInfoResponse></s:Body></s:Envelope>`
	FixtureFault     = `<?xml version="1.0"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><s:Fault><faultcode>s:Client</faultcode><faultstring>UPnPError</faultstring><detail><UPnPError xmlns="urn:dslforum-org:control-1-0"><errorCode>401</errorCode><errorDescription>Invalid Action</errorDescription></UPnPError></detail></s:Fault></s:Body></s:Envelope>`
)
