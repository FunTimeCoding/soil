package response

type ScreenSettings struct {
	FirmwareEnabled bool `xml:"Body>IPS_KVMRedirectionSettingData>EnabledByMEBx"`
	SessionTimeout  int  `xml:"Body>IPS_KVMRedirectionSettingData>SessionTimeout"`
}
