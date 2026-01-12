package docs

import (
	"github.com/google/wire"
	"github.com/swaggo/swag"
)

func SwaggerDoc() swag.Spec {
	return *SwaggerInfo
}

var DocsProvider = wire.NewSet(SwaggerDoc)
