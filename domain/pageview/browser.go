package pageview

import "regexp"

// Browser ids are BrowserPageviewEvent::BROWSERS.
const (
	BrowserUnknown = 0
	BrowserChrome  = 1
	BrowserEdge    = 2
	BrowserSafari  = 3
	BrowserFirefox = 4
	BrowserOpera   = 5
	BrowserIE      = 6
	BrowserSamsung = 7
	BrowserUC      = 8
	BrowserAndroid = 9
	BrowserQQ      = 10
	BrowserBaidu   = 11
	BrowserKaiOS   = 12
)

// browserRules is BrowserDetection.browser's if/elsif chain, in order.
var browserRules = []struct {
	re *regexp.Regexp
	id int
}{
	{regexp.MustCompile(`(?i)Edg`), BrowserEdge},
	{regexp.MustCompile(`(?i)Opera|OPR`), BrowserOpera},
	{regexp.MustCompile(`(?i)SamsungBrowser/`), BrowserSamsung},
	{regexp.MustCompile(`(?i)(?:UCBrowser|UC Browser)[/ ]`), BrowserUC},
	{regexp.MustCompile(`(?i)(?:MQQBrowser|QQBrowser)/`), BrowserQQ},
	{regexp.MustCompile(`(?i)(?:BIDUBrowser|BaiduBrowser)/`), BrowserBaidu},
	{regexp.MustCompile(`(?i)KaiOS/`), BrowserKaiOS},
	{regexp.MustCompile(`(?i)MSIE|Trident|IEMobile`), BrowserIE},
	{regexp.MustCompile(`(?i)Firefox|FxiOS`), BrowserFirefox},
	{regexp.MustCompile(`(?i)Chrome|CriOS`), BrowserChrome},
	{regexp.MustCompile(`(?i)Android.+Version/[\d.]+.+Safari/`), BrowserAndroid},
	{regexp.MustCompile(`(?i)Safari`), BrowserSafari},
}

// Browser is BROWSERS.fetch(BrowserDetection.browser(user_agent), unknown).
func Browser(userAgent string) int {
	for _, r := range browserRules {
		if r.re.MatchString(userAgent) {
			return r.id
		}
	}
	return BrowserUnknown
}
