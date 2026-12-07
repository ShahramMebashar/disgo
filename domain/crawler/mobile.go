package crawler

import (
	"regexp"
	"strings"
)

// MobileDevice is MobileDetection.mobile_device?.
func MobileDevice(userAgent string) bool {
	return strings.Contains(userAgent, "Mobile") && !strings.Contains(userAgent, "iPad")
}

// modernMobile is MobileDetection::MODERN_MOBILE_REGEX.
var modernMobile = regexp.MustCompile(`\(.*iPhone OS 1[6-9].*\)|\(.*iPad.*OS 1[6-9].*\)|Chrome/8[89]|Chrome/9[0-9]|Chrome/1[0-9][0-9]|Firefox/8[5-9]|Firefox/9[0-9]|Firefox/1[0-9][0-9]`)

// userAgentMaxLength is MobileDetection::USER_AGENT_MAX_LENGTH.
const userAgentMaxLength = 400

// ModernMobileDevice is MobileDetection.modern_mobile_device?, on the first
// 400 characters of the user agent.
func ModernMobileDevice(userAgent string) bool {
	if r := []rune(userAgent); len(r) > userAgentMaxLength {
		userAgent = string(r[:userAgentMaxLength])
	}
	return modernMobile.MatchString(userAgent)
}
