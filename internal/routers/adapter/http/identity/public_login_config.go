package identity

import (
	"strings"

	"github.com/retail-ai-inc/beanq/v4/internal/capture"
)

// Keep this allowlist separate from persisted credentials.
type publicLoginSettings struct {
	Google struct {
		Enabled bool `json:"enabled"`
	} `json:"google"`
	GoogleReCAPTCHA struct {
		Active  bool   `json:"active"`
		SiteKey string `json:"siteKey"`
	} `json:"googleReCAPTCHA"`
}

func publicLoginConfig(config *capture.Config) publicLoginSettings {
	var result publicLoginSettings
	if config == nil {
		return result
	}
	result.Google.Enabled = strings.TrimSpace(config.Google.ClientId) != "" &&
		strings.TrimSpace(config.Google.ClientSecret) != "" &&
		strings.TrimSpace(config.Google.CallBackUrl) != ""
	result.GoogleReCAPTCHA.Active = config.GoogleReCAPTCHA.Active
	result.GoogleReCAPTCHA.SiteKey = config.GoogleReCAPTCHA.SiteKey
	return result
}
