package constant

const (
	HostEnvironment     = "FRITZ_HOST"
	UserEnvironment     = "FRITZ_USER"
	PasswordEnvironment = "FRITZ_PASSWORD"
	DefaultHost         = "192.168.178.1"
	Port                = 49000
)

const (
	DevicePath      = "/upnp/control/deviceinfo"
	DeviceService   = "urn:dslforum-org:service:DeviceInfo:1"
	DeviceAction    = "GetInfo"
	InternetPath    = "/upnp/control/wanipconnection1"
	InternetService = "urn:dslforum-org:service:WANIPConnection:1"
	PPPPath         = "/upnp/control/wanpppconn1"
	PPPService      = "urn:dslforum-org:service:WANPPPConnection:1"
	ExternalAction  = "X_AVM-DE_GetExternalIPv6Address"
	PrefixAction    = "X_AVM-DE_GetIPv6Prefix"
)

const (
	ContentType    = `text/xml; charset="utf-8"`
	ActionHeader   = "SOAPACTION"
	ActionFormat   = `"%s#%s"`
	EnvelopeFormat = `<?xml version="1.0" encoding="utf-8"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/"><s:Body><u:%s xmlns:u="%s"/></s:Body></s:Envelope>`
)
