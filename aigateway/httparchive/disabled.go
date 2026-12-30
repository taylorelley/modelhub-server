//go:build !ee && !saas

package httparchive

import (
	"github.com/taylorelley/modelhub-server/common/config"
	"net/http"
)

func WrapTransport(base http.RoundTripper) http.RoundTripper {
	if base == nil {
		return http.DefaultTransport
	}
	return base
}
func Init(_ *config.Config) (func(), error) { return func() {}, nil }

func RegisterAuthHeader(_ string) {}
