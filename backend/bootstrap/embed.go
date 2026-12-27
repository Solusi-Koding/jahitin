package bootstrap

import (
	"net/http"

	"go.laravel.com/web"
)

// embeddable lets one other site show the app in a frame. A framed app gets its cookies only with SameSite=None;
// Partitioned keeps them apart per site, so other sites still cannot act as a signed-in user.
type embeddable struct{ origin string }

func (e embeddable) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	res.Header.Del("X-Frame-Options")
	res.Header.Set("Content-Security-Policy", "frame-ancestors 'self' "+e.origin)
	for _, c := range res.Cookies() {
		c.SameSite, c.Secure, c.Partitioned = http.SameSiteNoneMode, true, true
	}
	return res
}
