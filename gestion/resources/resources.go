package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var files embed.FS

var Views, _ = fs.Sub(files, "views")

// OpenAPI is the member API's specification, written by hand next to API.md.
//
//go:embed openapi.json
var OpenAPI []byte
