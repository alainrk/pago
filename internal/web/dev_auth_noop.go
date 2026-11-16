//go:build !dev

package web

import "net/http"

// registerDevAuthRoutes is the release-build half of the dev-only sign-in:
// without the dev build tag this version is compiled instead of the one in
// dev_auth.go, and it adds nothing. There is no runtime check to get around,
// because the dev login code is not in the binary at all.
func (s *Server) registerDevAuthRoutes(_ *http.ServeMux) {}
