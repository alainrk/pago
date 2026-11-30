// Package api holds the OpenAPI description of the Pago API, built by
// `make openapi`, so the web server can serve it.
package api

import _ "embed"

// SwaggerJSON is api/swagger.json.
//
//go:embed swagger.json
var SwaggerJSON []byte
