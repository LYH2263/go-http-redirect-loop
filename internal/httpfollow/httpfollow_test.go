package httpfollow

import (
	"net/url"
	"testing"
)

func TestRedirectKeepsHost(t *testing.T) {
	base, _ := url.Parse("https://api.example.com/v1/x")
	out, err := RewriteRedirect(base, "/v2/y")
	if err != nil {
		t.Fatal(err)
	}
	if out.Host != "api.example.com" || out.Path != "/v2/y" {
		t.Fatalf("got %s", out)
	}
}
