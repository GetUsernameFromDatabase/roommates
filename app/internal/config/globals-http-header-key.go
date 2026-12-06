package config

//lint:file-ignore ST1003 goal is to ignore underscore issues

type HTTPHeaderKey string

// constants for headers
// if there becomes a need to have more, could be nice to copy from
// https://pkg.go.dev/github.com/go-http-utils/headers#pkg-constants

// HTMX header
const (
	HHK_HXRequest    HTTPHeaderKey = "HX-Request"
	HHK_HXRedirect   HTTPHeaderKey = "HX-Redirect"
	HHK_HXLocation   HTTPHeaderKey = "HX-Location"
	HHK_HXRetarget   HTTPHeaderKey = "HX-Retarget"
	HHK_HXReselect   HTTPHeaderKey = "HX-Reselect"
	HHK_HXReswap     HTTPHeaderKey = "HX-Reswap"
	HHK_HXReplaceURL HTTPHeaderKey = "HX-Replace-Url"
	HHK_HXPushURL    HTTPHeaderKey = "HX-Push-Url"
	HHK_HXRefresh    HTTPHeaderKey = "HX-Refresh"
	HHK_HXCurrentURL HTTPHeaderKey = "HX-Current-URL"
	HHK_HXTarget     HTTPHeaderKey = "HX-Target"
)

const (
	HHK_AcceptLanguage HTTPHeaderKey = "Accept-Language"
	HHK_CacheControl   HTTPHeaderKey = "Cache-Control"
)

// https://gin-gonic.com/en/docs/middleware/security-headers/#what-each-header-protects-against

func (c HTTPHeaderKey) String() string {
	return string(c)
}
