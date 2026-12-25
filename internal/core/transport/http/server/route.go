package core_http_server

import (
	"net/http"

	core_http_middlewear "github.com/VadimaChernov/golang-todoapp/internal/core/transport/http/middleware"
)

type Route struct{
	Method string
	Path string
	Handler http.HandlerFunc
	Middleware []core_http_middlewear.MiddleWear
}
func(r *Route)WithmiddleWear()http.Handler{
	return core_http_middlewear.ChainMiddleWear(
			r.Handler,
			r.Middleware...,
		)
}