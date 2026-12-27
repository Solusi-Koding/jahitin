package tests

import (
	"net/http"
	"strings"
	"testing"

	"jahitin/database/seeders"
)

func TestOnlyTheChosenSiteMayFrameTheApp(t *testing.T) {
	attempt := map[string]any{"email": "owner@jahitin.test", "password": seeders.DemoPassword}
	res := testClient(t).PostJSON("/api/auth/login", attempt).AssertOK()
	if res.Header.Get("X-Frame-Options") != "SAMEORIGIN" || strings.Contains(strings.Join(res.Header.Values("Set-Cookie"), "\n"), "SameSite=None") {
		t.Fatalf("framing is open by default: %v", res.Header)
	}

	t.Setenv("EMBED_ORIGIN", "https://shop.test")
	client := testClient(t)
	res = client.PostJSON("/api/auth/login", attempt).AssertOK()
	if res.Header.Get("X-Frame-Options") != "" || res.Header.Get("Content-Security-Policy") != "frame-ancestors 'self' https://shop.test" {
		t.Fatalf("headers: %v", res.Header)
	}
	cookies := (&http.Response{Header: res.Header}).Cookies()
	if len(cookies) == 0 {
		t.Fatal("no session cookie")
	}
	for _, c := range cookies {
		if c.SameSite != http.SameSiteNoneMode || !c.Secure || !c.Partitioned {
			t.Fatalf("cookie does not work in a frame: %v", c)
		}
	}
	client.GetJSON("/api/admin/cash").AssertOK()
}
