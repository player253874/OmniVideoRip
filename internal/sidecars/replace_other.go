//go:build !windows

package sidecars

import (
	"net/http"
	"net/url"
	"os"
)

func replaceComponentFile(source, target string) error { return os.Rename(source, target) }

func systemProxyForRequest(req *http.Request) (*url.URL, error) {
	return http.ProxyFromEnvironment(req)
}
