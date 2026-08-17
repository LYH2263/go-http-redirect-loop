package httpfollow

import "net/url"

func RewriteRedirect(base *url.URL, location string) (*url.URL, error) {
	loc, err := url.Parse(location)
	if err != nil {
		return nil, err
	}
	return base.ResolveReference(loc), nil
}
