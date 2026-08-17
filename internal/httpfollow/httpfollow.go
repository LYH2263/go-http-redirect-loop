package httpfollow

import "net/url"

func RewriteRedirect(base *url.URL, location string) (*url.URL, error) {
	loc, err := url.Parse(location)
	if err != nil {
		return nil, err
	}
	// BUG: drop host, keep only path
	out := &url.URL{Path: loc.Path, RawQuery: loc.RawQuery}
	return out, nil
}
