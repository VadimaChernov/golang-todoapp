package core_http_middlewear

import "net/http"

type MiddleWear func(http.Handler) http.Handler

func ChainMiddleWear(
	h http.Handler,
	m ...MiddleWear,
)http.Handler{
	if len(m) == 0{
		return h
	}
	for i := len(m) -1; i>=0; i--{
		h = m[i](h)
	}
	return h
}