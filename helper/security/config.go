package security

type Security struct {
	HTTP HTTP `json:"http" mapstructure:"http"`
}

type HTTP struct {
	Header Header `json:"header" mapstructure:"header"`
	Cookie Cookie `json:"cookie" mapstructure:"cookie"`
}

type Header struct {
	XSSProtection         string `json:"xssProtection" mapstructure:"xssProtection"`
	ContentTypeNosniff    string `json:"contentTypeNosniff" mapstructure:"contentTypeNosniff"`
	XFrameOptions         string `json:"xFrameOptions" mapstructure:"xFrameOptions"`
	HSTSMaxAge            *int   `json:"hstsMaxAge" mapstructure:"hstsMaxAge"`
	ContentSecurityPolicy string `json:"contentSecurityPolicy" mapstructure:"contentSecurityPolicy"`
	ReferrerPolicy        string `json:"referrerPolicy" mapstructure:"referrerPolicy"`
}

type Cookie struct {
	Name     string `json:"name" mapstructure:"name"`
	Path     string `json:"path" mapstructure:"path"`
	Domain   string `json:"domain" mapstructure:"domain"`
	HTTPOnly *bool  `json:"httpOnly" mapstructure:"httpOnly"`
	Secure   *bool  `json:"secure" mapstructure:"secure"`
	SameSite string `json:"sameSite" mapstructure:"sameSite"`
}
