// Package openapi serves the member API's OpenAPI specification, for tools that generate clients.
package openapi

import (
	"encoding/json"

	"go.laravel.com/web"

	"app/resources"
)

func Show(r *web.Request) *web.Response {
	return web.JSON(json.RawMessage(resources.OpenAPI))
}
