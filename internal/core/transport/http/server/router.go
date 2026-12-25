package core_http_server

import (
	"fmt"
	"net/http"

	core_http_middlewear "github.com/VadimaChernov/golang-todoapp/internal/core/transport/http/middleware"
)

type ApiVersion string

var (
	ApiVersion1 = ApiVersion("v1")
	ApiVersion2 = ApiVersion("v2")
	ApiVersion3 = ApiVersion("v3")
)

type APIVersionRouter struct {
	*http.ServeMux
	apiVersion ApiVersion
	middlewear []core_http_middlewear.MiddleWear
}

func NewAPIVersionRouter(
	ApiVersion ApiVersion,
	middlewear ...core_http_middlewear.MiddleWear,
	) *APIVersionRouter {
	return &APIVersionRouter{
		ServeMux:   http.NewServeMux(),

		apiVersion: ApiVersion,
	}
}

func (r *APIVersionRouter) RegisterRouter(routes ...Route) {
	for _, route := range routes {
		pattern := fmt.Sprintf("%s %s", route.Method, route.Path)
		r.Handle(pattern, route.WithmiddleWear())
	}

}
func(r *APIVersionRouter)WithMiddleweare()http.Handler{
	return  core_http_middlewear.ChainMiddleWear(
			r,
			r.middlewear...
		)
}
