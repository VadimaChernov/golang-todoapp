package core_http_response

import "net/http"

var StatusCodUnitialized = -1

type ResponseWriter struct{
	http.ResponseWriter
	statusCode int
}

func NewResponseWriter(w http.ResponseWriter)*ResponseWriter{
	return  &ResponseWriter{
		ResponseWriter: w,
		statusCode: StatusCodUnitialized,
	}
}

func(rw *ResponseWriter)WriteHeader(statusCode int){
	rw.ResponseWriter.WriteHeader(statusCode)
	rw.statusCode = statusCode
}

func(rw *ResponseWriter)GetStatusCodeOrPanic()int{
	if   rw.statusCode == StatusCodUnitialized{
		panic("no srarus code set")
	}
	return  rw.statusCode
}
